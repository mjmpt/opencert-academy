---
id: vaultadv-l-027
exam: vault-advanced
exam_version: Vault 1.16
objective_ids:
- vault-advanced-4c
lang: en
title: Promote a disaster recovery secondary safely
summary: Verify replication state, authorize promotion, and manage client and peer recovery during a Vault
  DR failover.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/vault/docs/enterprise/replication/disaster-recovery
  title: Disaster recovery replication
  checked: '2026-12-13'
  expect:
  - A DR secondary receives every change from its primary, including tokens and leases
  - Vault never promotes a DR secondary on its own
- url: https://developer.hashicorp.com/vault/docs/enterprise/replication/disaster-recovery/failover
  title: DR failover
  checked: '2026-12-13'
  expect:
  - Vault does not promote a DR secondary on its own
  - The cluster becomes the DR primary.
- url: https://developer.hashicorp.com/vault/api-docs/system/replication/replication-dr
  title: Disaster recovery replication API
  checked: '2026-12-13'
  expect:
  - DR operation token used to authorize this request.
  - POST /sys/replication/dr/secondary/promote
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
A regional power failure takes the primary Vault cluster offline for a financial services team. The secondary site is healthy, but the network team cannot yet tell whether the primary hosts are down or only isolated from the secondary. The incident commander needs a safe decision process before clients are redirected.
:::

## What you need to know

### A DR secondary is warm, not active

Vault Enterprise disaster recovery replication maintains a warm standby cluster. The secondary receives changes from its primary, including configuration, policies, secrets, tokens, and leases. It does not serve the ordinary client workload while it remains a secondary. Most client API requests are rejected in this mode. This behavior is intentional: it prevents a standby from silently acting as a second writer.

The mirrored token and lease data matters during a real failover. After promotion, applications can continue with the tokens and leases they already hold, subject to normal expiration and service health. They still need a working route to the newly promoted cluster. Promotion does not update DNS, load balancers, application configuration, or client retry settings for you.

DR replication is not a point-in-time recovery mechanism. It faithfully replicates changes, which includes deletion, corruption, and accidental configuration. A bad policy change can reach the secondary just as a valid change can. Maintain and test snapshots or another supported backup approach alongside replication. Replication addresses loss of a cluster; backups address recovery from an unwanted replicated state.

### Establish that failover is warranted

Vault does not automatically promote a DR secondary. If the secondary lost contact because of a network partition, it cannot reliably infer that the primary is destroyed. Automatic promotion in that situation could create two primaries. Operators must distinguish primary failure from loss of the replication path and decide when the risk of continued outage exceeds the risk of split brain.

Use independent evidence. Check site power, host reachability through a separate management network, storage health, and the primary cluster's operational status. Ask the incident commander to declare the recovery point and recovery time objectives relevant to the event. Confirm whether the primary might return and whether operators can fence it from clients and replication peers. Do not equate an unhealthy replication connection with proof that the primary is gone.

Use a tested runbook with named authority. Record replication status, expected client changes, and failback steps. Identify who holds the DR operation token and how to retrieve it securely.

### Promotion authorization and endpoint

Promotion is an Enterprise DR operation. The API endpoint is `POST /v1/sys/replication/dr/secondary/promote`; the CLI offers a corresponding `vault write` operation. The request must be made against the secondary and authorized with a DR operation token. DR operation tokens are distinct from ordinary client tokens and are used to authorize restricted replication actions. Keep them under the same change control as other high-impact credentials.

The endpoint accepts `dr_operation_token`. It also accepts `primary_cluster_addr` when the address advertised by the primary is not directly reachable and a supported alternate route is required. A `force` parameter can bypass certain safety checks. Treat force as an exceptional recovery control, not as the default response to an unexplained error. First determine which check failed and whether the underlying condition makes promotion unsafe.

Promotion changes the cluster's role. It does not merge concurrent writes from two primaries. The prior primary must be isolated or demoted before it can rejoin safely. If it returns unexpectedly, keep it from accepting client traffic, record the state, and follow the documented recovery sequence. Do not point some client populations to each cluster while deciding which data is authoritative.

### Client behavior and replication topology

Clients need a controlled endpoint change. DNS or a load balancer can direct applications to the new primary, but cached addresses and long-lived connections may delay convergence. Use health checks that verify Vault serves requests, coordinate client retries, and validate authentication and policies with a canary before restoring the full workload.

If the former primary had downstream DR secondaries, those relationships need attention. Promotion can require new secondary activation tokens. Inventory performance replication relationships too. Only one performance primary should be active at a time; multiple primaries risk data loss. Follow the procedure for the actual topology rather than assuming the role change updates every peer.

### Promotion versus performance replication

DR and performance replication solve different problems. A DR secondary is intended to take over after a primary failure. Performance replication serves local client workloads in multiple clusters and keeps data synchronized for that design. A performance secondary is not a substitute for the DR promotion procedure. Read the cluster role and replication status before running an endpoint whose name contains `promote`.

| Situation | Appropriate interpretation | Operator action |
| --- | --- | --- |
| A DR secondary mirrors a failed region | Standby is not serving clients | Confirm failure, authorize and promote it |
| A DR secondary cannot reach its primary | Cause is ambiguous | Investigate partition versus failure; do not infer failover |
| Regional clients need lower latency | Availability topology may be performance replication | Do not promote a DR cluster as a latency shortcut |
| Replicated data is corrupted | Replication may copy the corruption | Use a known-good backup or recovery plan |

## How it works in practice

The following is a runbook sketch. Replace the illustrative names and address with the environment's approved values. Protect the operation token as a secret. Do not paste it into a shared shell transcript.

1. Declare the incident and freeze unrelated Vault changes. The commander records the affected region, first observed failure, and authorized recovery decision.
2. Verify the primary through out-of-band monitoring. Check the replication status and record the most recent known health and lag. Confirm the secondary is the intended DR secondary.
3. Fence the original primary if it might still accept traffic. This can involve disabling its client route and preventing it from rejoining the production service until recovery staff inspect it.
4. Retrieve the DR operation token from the approved secret store. Use a short-lived shell with restricted access. The API shape is shown below; the token value is deliberately omitted.

```shell
curl --header "X-Vault-Token: $DR_OPERATION_TOKEN" \
  --request POST \
  https://vault-dr.example.net/v1/sys/replication/dr/secondary/promote
```

5. Confirm the response and then query the cluster status using an approved operator identity. Verify the new role is DR primary and record the event in the change record without copying the token.
6. Route a canary client to the promoted endpoint. Validate a safe read, authentication, and expected policy decision. Then move application traffic in controlled groups and monitor errors, latency, and audit events.
7. Keep the former primary fenced. Decide whether downstream DR secondaries need new activation tokens and use the documented workflow. Rebuild the old region as a secondary only after the incident team has established which cluster is authoritative.

If a safety check rejects promotion, do not immediately retry with `force`. Capture the error and compare cluster versions and topology with the runbook. A successful response alone does not prove that applications use the intended cluster; validate access and audit visibility from the client path.

### Case evidence and decision

:::predict Clients cannot reach the primary and replication is disconnected, but its management endpoint answers and storage checks pass. What must be established before invoking promotion?
Do not promote based only on client outage and disconnected replication. The answering management endpoint and healthy storage are competing evidence that the primary may exist behind a routing or service failure. Establish through independent paths whether it can accept writes, and fence it from clients if failover becomes necessary. Confirm the secondary identity, name the authorized decision maker, and retrieve the DR operation token only after the decision. If the primary is functioning, repair the client route or replication path instead of creating a second primary. If it is lost, promote the secondary through the approved endpoint, verify its role, and move a canary before broad routing changes. Keep the former primary isolated if it returns. These steps resolve ambiguity before a high-impact role change.
:::

```oca-lab
{
  "id": "vault-advanced-l-027-decision",
  "type": "branch",
  "title": "Evidence based operations decision",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The primary management endpoint answers despite a client outage. What should be established?",
      "choices": [
        {
          "label": "Establish whether the primary can accept writes through independent checks and fence it if approved.",
          "verdict": "best",
          "outcome": "The operator verifies which cluster can accept writes.",
          "explain": "A reachable management endpoint alone cannot establish the state of application traffic.",
          "next": "second"
        },
        {
          "label": "Promote when the secondary health check passes.",
          "verdict": "avoid",
          "outcome": "The old primary may still accept writes.",
          "explain": "A healthy secondary establishes its own readiness only."
        }
      ]
    },
    "second": {
      "prompt": "Primary loss is confirmed and the old primary is fenced. What next?",
      "choices": [
        {
          "label": "Use force and leave the former primary reachable.",
          "verdict": "avoid",
          "outcome": "The old write path is reintroduced.",
          "explain": "Reconnecting the former primary before the documented recovery procedure risks conflicting updates."
        },
        {
          "label": "Promote the verified secondary with the DR operation token, confirm role, and validate a canary.",
          "verdict": "best",
          "outcome": "The first application check runs against a verified primary.",
          "explain": "Keep the former primary isolated during validation and record the role and canary result."
        }
      ]
    }
  },
  "trademark": "Illustrative Vault operations exercise. HashiCorp and Vault are trademarks of HashiCorp, Inc. OpenCert Academy is not affiliated with or endorsed by HashiCorp."
}
```

:::warning Common pitfalls
- Promoting after a lost replication connection alone. A partition can make a healthy primary appear absent. Gather independent evidence and obtain the incident decision first.
- Assuming the secondary is a live read replica. It rejects most client requests until promoted. Test the promotion path during recovery exercises.
- Treating replication as a backup. It also reproduces deletions and corruption. Keep snapshots and rehearse restoration separately.
- Forgetting to fence the old primary. Two writable clusters can create divergent changes. Block client access before the former primary returns.
- Putting the DR operation token in shell history or an incident ticket. Retrieve it through an approved secret mechanism and keep it out of logs.
- Redirecting every client at once. Start with a canary, check policy and authentication behavior, and expand traffic while monitoring.
:::

:::exam-lens Exam focus
- Recognize that a DR secondary is a warm standby and does not serve normal clients before promotion.
- Explain why Vault does not perform automatic DR promotion when replication connectivity is lost.
- Identify that promotion targets the secondary and requires a DR operation token.
- Separate recovery from a cluster loss from restoration after replicated data corruption.
- Include fencing, client routing, and downstream replication in the operational consequences of promotion.
:::

## Summary

- DR replication keeps a warm copy of configuration, secrets, tokens, and leases.
- A secondary does not automatically become primary, even when it loses contact.
- Establish the incident condition and authorize promotion through a controlled runbook.
- The promotion API is restricted and requires a DR operation token.
- Route clients and repair replication relationships as separate recovery tasks.
- Replication does not replace snapshots or other point-in-time recovery controls.
