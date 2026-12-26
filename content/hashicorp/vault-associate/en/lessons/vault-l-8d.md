---
id: vault-l-8d
exam: vault-associate
exam_version: Vault Associate 003; Vault 1.19
objective_ids:
- vault-8d
title: Choose disaster recovery or performance replication
summary: Choose disaster recovery or performance replication.
sources:
- url: https://developer.hashicorp.com/vault/docs/enterprise/replication
  title: Vault Enterprise replication | HashiCorp Developer
  checked: '2026-12-12'
  expect:
    - Vault Enterprise replication copies data from one Vault cluster, the primary, to one or more other Vault clusters, the secondaries.
- url: https://developer.hashicorp.com/vault/docs/enterprise/replication/disaster-recovery
  title: Disaster recovery replication | HashiCorp Developer
  checked: '2026-12-12'
  expect:
  - you promote the DR secondary to primary
  - clients continue with the tokens and leases they already have
- url: https://developer.hashicorp.com/vault/docs/enterprise/replication/performance
  title: Performance replication | HashiCorp Developer
  checked: '2026-12-12'
  expect:
  - Requests that write to replicated storage need the primary
  - Changes reach secondaries asynchronously
  - clients must authenticate again on the new primary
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
A financial services company serves applications from two regions using Vault Enterprise. A regional outage plan proposes one secondary cluster, but the application team also wants local reads in both regions to reduce latency. The architecture review must decide whether disaster recovery replication, performance replication, or both fit those separate goals, and what clients should expect during disconnection or promotion.
:::

## What you need to know

### Replication works between clusters

Vault Enterprise replication copies data from a primary cluster to secondary clusters. It is a cluster-to-cluster architecture, not a substitute for the nodes and storage replication inside a single high availability cluster. Nodes in a cluster coordinate through that cluster’s storage design. A secondary cluster is a separate Vault cluster with its own local nodes and clients.

The primary is the system of record for replicated changes. It asynchronously ships changes to secondaries as write-ahead log entries, and secondaries apply those updates. This means replication can provide a useful nearby or standby copy, but a change is not necessarily visible on every secondary at the exact same instant as it is written on the primary. A design should account for replication lag and verify the behavior of the specific operation before promising read-after-write consistency across regions.

The two replication types serve different purposes. Disaster recovery (DR) replication maintains a warm standby that can be promoted if the primary fails. Performance replication adds clusters that can serve client requests closer to users. Neither term means that the cluster has no operational dependencies. Network connectivity, licensing, seal configuration, monitoring, client routing, and a tested recovery procedure remain part of the design.

### Disaster recovery keeps a standby

A DR secondary mirrors the primary’s configuration and data, including tokens and leases, and does not serve ordinary client requests as an active regional service. It remains a standby. If the primary becomes unavailable, an operator can promote the DR secondary according to the documented procedure. Clients then need to reach the promoted cluster. Because the replicated tokens and leases are present, this differs from performance promotion, where clients must authenticate again on the newly promoted primary.

Promotion is an operational decision, not an automatic consequence of a health alarm. The incident team must determine whether the primary is truly unavailable, whether the secondary is sufficiently current, who is authorized to generate the required operation token, and how traffic will be redirected. If both clusters accept writes as independent primaries during a network partition, the teams can create conflicting state and data loss when they reconnect. The runbook must prevent split-brain actions and identify the authority that declares a failover.

Disaster recovery planning includes the secondary’s ability to become operational under the failure scenario. Confirm its region, network paths, seal behavior, access to any external auto-unseal service, and custodian availability if manual unseal is required. A secondary in a separate region is not useful if its key provider or operator access depends on the failed region. Test promotion and client routing in a controlled exercise, then document the exact owner for each step.

### Performance replication serves regional clients

Performance replication supports clusters that serve client requests near their users. A performance secondary can answer requests using the data it has replicated. It is not simply another HA node: it is a separate cluster with its own endpoint and authentication behavior. A client must be configured to use the appropriate cluster, and the team must understand which operations require communication with the primary.

Performance secondaries can serve local reads while connected and may continue serving requests they can complete from local data if disconnected. Requests that write replicated data need the primary, so those writes fail while the connection is unavailable. Replication is asynchronous, so a secondary may briefly return an older value after a write to the primary. This matters for workflows that write a secret in one region and immediately read it in another. Design clients to use the authoritative endpoint when they need current state.

Some data and operations have local behavior. Do not infer that every mount, lease, token, or operation is replicated in the same way. Consult the current feature documentation for the exact engine and operation. The architecture should identify which paths are local, which are replicated, and what the application does when a write cannot reach the primary. A retry policy should avoid turning an outage into repeated load or silently routing a sensitive write to an unintended endpoint.

| Requirement | DR replication | Performance replication |
|---|---|---|
| Main goal | Warm standby for primary failure | Serve client requests near regional users |
| Secondary’s normal role | Standby, not ordinary client serving | Serves requests using replicated and local data |
| Writes to replicated data | Performed through the primary before failover | Require a connection to the primary |
| Primary failure action | Promote the DR secondary and redirect clients | Promote or reconfigure according to the documented recovery plan; clients authenticate again after promotion |
| Consistency concern | Replication may lag before failover | A secondary can briefly return data older than the primary |

### Select by failure and latency objectives

Start with the problem statement. If the business needs a recoverable standby after a regional outage, evaluate DR replication and recovery objectives. If users need Vault requests served from a nearby region during normal operation, evaluate performance replication. An organization may use both types for different reasons, but that adds clusters, credentials, monitoring, routing rules, and operational procedures. Do not deploy both merely because both are available.

Define the recovery point the business can tolerate and measure how quickly the secondary receives changes under representative load. Define the recovery time objective, including detection, decision, promotion, DNS or load-balancer changes, and application validation. For performance clusters, measure request latency and verify behavior during a primary link failure. The terms “replicated” and “near real time” do not establish a guaranteed zero-lag recovery point.

Client configuration is part of the architecture. Applications need a stable endpoint strategy, authentication appropriate to the target cluster, retry behavior, and a way to distinguish a read from a write that requires the primary. For DR, a failover plan needs a clear primary authority and a controlled traffic switch. For performance, regional routing should send clients to the intended secondary without confusing cluster identity or policy configuration.

## How it works in practice

For the financial company, write two separate runbooks. The DR procedure begins by declaring the primary unavailable, checking the DR secondary’s replication and seal status, obtaining the documented DR operation token through authorized key holders, promoting the secondary, and redirecting clients. The incident commander records each checkpoint. Application owners then validate authentication and a safe read before broad traffic moves. The team must also define how to rebuild or re-establish replication after the incident.

The performance procedure keeps the primary authoritative for replicated writes. Regional applications use their nearby performance cluster for supported requests. If a link to the primary fails, local requests that can be served from available data may continue, while writes to replicated data fail. Applications should surface this state and follow a bounded retry or queue strategy only where the business operation permits it. They must not claim that a failed write succeeded just because a local read endpoint remains healthy.

During a test, record timestamps for a controlled non-sensitive update at the primary and its appearance at each secondary. This measures observed lag without assuming a fixed guarantee. Then interrupt connectivity only in an isolated test environment and confirm the documented behaviors: which reads succeed, which writes fail, what monitoring reports, and how clients recover. For DR, rehearse promotion and routing with a change record, then return to the intended topology using the official procedure. Never experiment by promoting production clusters without an approved incident or maintenance plan.

The review should include a failure-domain diagram showing primary region, DR location, performance locations, client routes, external seal dependencies, and operators authorized to promote. Attach owners to monitoring alerts and the promotion decision. Record whether applications must reauthenticate, how they discover the new endpoint, and what reconciliation is required for operations attempted during an outage. A diagram without these behaviors can hide a split-brain risk.

### Worked diagnostic: regional latency and outage recovery are different needs

A service owner reports slow reads from a distant region and asks for disaster recovery replication. The requirements record also says the service must continue local reads during normal operation and tolerate a primary outage. Latency and outage recovery are separate goals, and replication modes have different client behavior. Confirm whether the business needs an active regional read path, a standby that can be promoted after failure, or both. Then check documented support, replication lag expectations, write routing, promotion procedure, and client endpoint behavior for the selected mode. Do not promise zero lag or automatic failover from the word “replication.” Validate the plan in a non-production environment with representative reads, writes, and a controlled connectivity interruption.

:::predict A team needs nearby reads during normal operation and a recoverable standby after a regional outage. What should be decided before choosing a replication mode?
Separate the latency goal from the disaster-recovery goal, then compare the documented behavior and operational requirements of performance and DR replication. If both are needed, document the added clusters, routing, promotion, consistency, and recovery procedures. Measure lag and test client behavior rather than assuming instantaneous replication or automatic failover.
:::

:::warning Common pitfalls
- **Using DR replication to reduce normal request latency.** A DR secondary is a standby. Use performance replication when regional request serving is the goal.
- **Treating performance replication as a backup.** It is a serving architecture with specific replication behavior, not a replacement for backup and restore planning.
- **Assuming every secondary read is current.** Asynchronous updates can create a brief stale-read window. Route consistency-sensitive reads appropriately.
- **Expecting replicated writes to succeed while disconnected from the primary.** Writes to replicated storage require the primary connection.
- **Promoting both sides during a partition.** Independent primaries can conflict. Define one promotion authority and a controlled failover sequence.
- **Forgetting client identity after promotion.** Performance promotion requires clients to authenticate again on the new primary; plan endpoint and credential behavior.
:::

:::exam-lens Exam focus
- Distinguish DR replication’s standby role from performance replication’s request-serving role.
- Match each replication type to recovery or regional latency requirements.
- Explain primary and secondary responsibilities and asynchronous update behavior.
- Predict the effect of losing the primary connection on replicated writes and secondary reads.
- Identify promotion, client routing, and split-brain risks in a recovery scenario.
:::

## Summary

- Vault Enterprise replication copies changes between separate clusters, asynchronously.
- DR replication provides a warm standby for primary failure and requires controlled promotion.
- Performance replication adds clusters that serve regional clients, with writes to replicated data depending on the primary.
- A secondary can briefly return older data because replication is not instantaneous.
- Recovery plans need a promotion authority, seal and network checks, endpoint changes, and application validation.
- Use current feature documentation to confirm behavior for each engine and operation.
