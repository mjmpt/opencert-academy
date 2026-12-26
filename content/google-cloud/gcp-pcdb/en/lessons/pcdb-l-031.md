---
id: pcdb-l-031
exam: gcp-pcdb
exam_version: Exam guide v1.2
objective_ids:
- gcp-pcdb-2.4
lang: en
title: Plan Bigtable replication for throughput and cost
summary: Compare adding nodes with adding a replica cluster, account for eventual consistency, and size each cluster
  for its own work.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/bigtable/docs/replication-performance
  title: Replication and performance (Google Cloud Bigtable)
  checked: '2026-12-13'
  expect:
  - Enabling replication affects the performance of a Bigtable instance
- url: https://docs.cloud.google.com/bigtable/docs/replication-overview?hl=en
  title: Replication overview (Google Cloud Bigtable)
  checked: '2026-12-23'
  expect:
  - Replication can improve both durability and availability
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
A travel service runs Bigtable in one region and plans to serve travelers from another region. The product team expects lower read latency and wants service continuity during a zone outage. A proposed change adds a second cluster with the same node count as the first. The database engineer must explain what replication improves, what it costs, and why write throughput may not rise.
:::

:::predict A second Bigtable cluster improves local reads, but write throughput has not increased and replication delay rises during peak writes. What should the engineer conclude?
A replica can provide another serving location, but it adds replication work and does not by itself raise aggregate write capacity. Compare per-cluster load, routing, and replication delay under representative peak traffic. Keep the write-capacity claim separate from the local-read benefit.
:::

## What you need to know

### Replication changes both resilience and work

A Bigtable instance can contain clusters in multiple zones or regions. Replication copies data changes between clusters and can improve availability and durability when a location is unavailable. It can also place data access closer to users. Those benefits come with replication work: each cluster must handle application traffic and the additional work of exchanging updates. A replicated topology is not equivalent to adding compute nodes to one cluster.

The distinction matters when forecasting throughput. Adding nodes to a single cluster can increase the capacity available to that cluster. Adding a second cluster distributes data across failure domains, but writes must be propagated. Google documents that replication does not increase write throughput and can reduce it because clusters spend CPU resources pulling changes from one another. The topology may be the right choice for availability and read locality, but it should not be selected as a write-scaling shortcut.

### Understand routing and consistency

Bigtable application profiles determine how requests are routed. Multi-cluster routing can send requests to a nearby cluster and can reduce read latency for distributed users. With this mode, replication is eventually consistent. A write acknowledged in one location may not be visible immediately to a read served by another cluster. Cross-region distance generally increases replication latency compared with clusters in the same region.

Single-cluster routing can be appropriate when an application needs a defined cluster for a workload or needs read-after-write semantics on that cluster. It also can separate traffic patterns. The tradeoff is that the application does not receive the same nearest-cluster behavior across all clusters. Routing must match the application's correctness needs. Do not select multi-cluster routing solely from a latency graph if a client assumes that a subsequent read always sees its latest write.

### Budget each cluster independently

Replication uses resources in every cluster. A replicated cluster often needs more nodes than a comparable single-cluster deployment because it has replication work in addition to the application workload. Autoscaling settings and scaling activity are independent per cluster, so configure and evaluate each cluster separately. Similar configurations may be a useful starting point, but distinct traffic, region, and service objectives can call for different bounds.

The cost comparison should include the complete topology. A second cluster adds provisioned capacity and ongoing operating responsibility. If the main requirement is more write capacity in one location, adding nodes to the existing cluster may fit better. If the requirement includes regional access or resilience, replication may justify the extra resources. A multi-cluster layout can still need more nodes at each site than expected, so forecast replication overhead and monitor actual CPU and latency after rollout.

### Compare the capacity change

| Change | Read behavior | Write behavior | Main cost consideration |
|---|---|---|---|
| Add nodes to one cluster | More capacity in that cluster | Can increase cluster write capacity | More nodes in one failure domain |
| Add a replicated cluster | Can improve locality with multi-cluster routing | Does not increase write throughput by itself | Capacity and replication work in each cluster |
| Use single-cluster routing | Keeps a request on a chosen cluster | Writes still replicate to peers | May not provide nearest-cluster reads |
| Use multi-cluster routing | Requests can go to a nearby cluster | Replication adds work; reads may be eventually consistent | Each serving cluster needs adequate headroom |

## How it works in practice

The engineer starts by writing down the service objectives: maximum read latency for each region, acceptable freshness for travel availability data, recovery expectations, and a cost ceiling. The team runs representative read and write traffic against the current cluster and records throughput, CPU, and latency. It separates point lookups from writes so a proposed topology can be evaluated against the actual workload rather than a single aggregate rate.

For an early comparison, the team models two alternatives. The first increases nodes in the current cluster. It directly adds capacity to the cluster handling writes and reads, but does not add another failure location. The second adds a cluster in the second region. It can serve local reads and improve resilience, but the engineer budgets additional capacity for both clusters and verifies how the application profile routes requests. The team rejects any proposal claiming the second cluster alone will double write throughput.

The application owners then classify reads. A traveler reading an availability view can tolerate a short propagation delay if the product displays an update timestamp. A booking confirmation must not assume a remote read immediately reflects a just-submitted reservation. That operation stays on a path with appropriate consistency behavior. The team configures routing around those semantics and tests a write followed by reads through each intended path.

During a controlled rollout, operators compare per-cluster CPU, request latency, replication behavior, and application errors. If latency rises after adding a cluster, they check whether the client library is current and whether the serving cluster is under-provisioned for its traffic plus replication work. They also compare results across regions because distance affects propagation time. A cost review uses actual cluster capacity and traffic, not only the node count shown in the original proposal.

A decision note can capture the reasoning:

```text
Goal: regional read locality and additional failure-domain coverage
Write objective: unchanged by replica addition alone
Read policy: multi-cluster for tolerant browse requests
Freshness-sensitive flow: retain a path with read-after-write behavior
Capacity review: tune autoscaling separately for each cluster
Exit signal: latency, errors, replication behavior, and total provisioned cost
```

This review treats replication as a data placement and routing choice with capacity consequences. It does not confuse redundancy with extra write throughput. The topology is accepted only after the application behavior, per-cluster capacity, and operational cost have been tested against the stated service needs.

:::warning Common pitfalls
- **Adding a cluster to double writes.** Replication requires each cluster to process changes and does not increase write throughput by itself.
- **Assuming remote replicas are immediately current.** Multi-cluster routing uses eventual consistency; make freshness requirements explicit.
- **Sizing only the original cluster.** Each cluster performs replication work and can need additional nodes.
- **Copying scaling settings without checking workload differences.** Configure each cluster based on its own traffic and objectives.
- **Ignoring routing policy.** Application profiles determine where requests run and therefore affect latency and consistency behavior.
:::

:::exam-lens Exam focus
- Distinguish adding nodes for capacity from adding clusters for placement and resilience.
- Explain the write-throughput cost of replication and its impact on cluster resources.
- Select routing based on locality, workload separation, and freshness needs.
- Include each cluster's capacity and cost in a replication decision.
:::

## Summary

- Replication can improve availability, durability, and read locality.
- Replication does not inherently increase write throughput.
- Multi-cluster routing is eventually consistent and can reduce read latency.
- Each replicated cluster handles replication work as well as application traffic.
- Choose topology and routing from workload semantics, performance objectives, and total cost.
