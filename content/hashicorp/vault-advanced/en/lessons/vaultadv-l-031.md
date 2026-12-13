---
id: vaultadv-l-031
exam: vault-advanced
exam_version: Vault 1.16
objective_ids:
- vault-advanced-6b
lang: en
title: Route read traffic to performance standbys
summary: Distinguish ordinary HA standbys from Enterprise performance standbys and validate read handling and request
  forwarding.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/vault/docs/enterprise/performance-standby
  title: Use performance standby nodes
  checked: '2026-12-13'
  expect:
  - Vault Enterprise offers additional features that allow HA nodes to service read-only requests on the local standby
    node.
  - If the request is read-only the Performance Standby will handle the requests locally.
- url: https://developer.hashicorp.com/vault/docs/concepts/ha
  title: High Availability
  checked: '2026-12-13'
  expect:
  - high availability mode
  - active node
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

## Scenario

A national insurance company operates one Vault Enterprise cluster for application credentials. Its active node is healthy, but a burst of policy and KV reads is consuming CPU there while two standby nodes remain mostly idle. The platform team needs more read capacity without creating a separate replication topology or changing how applications authenticate.

## What you need to know

### Ordinary standby and performance standby

Vault high availability uses an active node and standby nodes when the storage backend supports HA. An ordinary standby is ready to take over active duties if the current active node becomes unavailable. It does not generally serve client reads as an independent worker. Vault Enterprise adds performance standby behavior: a standby can process requests that do not modify Vault storage on its own local node. This is a capacity feature inside the HA cluster, not a second cluster.

A read-only request is one that does not change Vault storage. The exact endpoint and operation matter. Reading a KV value or policy can often be completed locally. A request that writes a secret, changes a policy, creates an auth role, or otherwise changes replicated storage must reach the active node. The standby forwards such a request through its server-to-server connection. Applications can use a common routing layer, but the routing layer should understand that writes reaching a performance standby incur an extra network hop.

Performance standbys depend on request forwarding and cluster communication. During promotion to performance mode, a standby receives a newly generated private key and certificate and establishes a mutually authenticated TLS connection over the cluster port. Firewall rules, certificates, and cluster addresses are therefore part of request service, not just replication internals. A broken cluster connection can impair forwarding or updates even while the node accepts a client TCP connection.

### Workload fit and limits

Use performance standbys when one cluster needs to serve a high volume of local read requests and the active node is constrained by those requests. They can increase the aggregate capacity for eligible reads without moving clients to a separately administered cluster. They can also reduce load on the active node. They do not make writes parallel: storage-changing operations still converge on the active node, so a write-heavy workload may see little benefit.

Performance standby behavior is a Vault Enterprise feature and requires an appropriate Enterprise license or HCP Vault Dedicated cluster. Community Vault can provide HA with supported storage, but the Enterprise read-serving behavior is not available there. Confirm licensing and version support before designing a capacity plan around this feature.

Do not confuse a performance standby with a performance secondary. The first is a node in one HA cluster, shares the cluster's active state, and forwards writes to its active node. The latter is a separate Enterprise cluster connected through performance replication. A secondary can serve more request classes locally, including some writes to its local-only mounts, and it has independent tokens and leases. It also introduces asynchronous replication and regional consistency decisions.

### Routing and client behavior

Vault can register a performance standby tag in Consul when service registration is enabled. A service discovery name can then target only nodes with that tag. A load balancer can also check the `sys/health` endpoint to identify a performance standby. Make routing decisions using documented node health information rather than static assumptions about which server is active or standby.

A request that is read-only can be completed on the performance standby. A write to storage is forwarded. Because forwarding adds a hop, sending all traffic to standbys can make write latency worse. A team with separate read and write paths may direct known reads to the standby pool and known writes to the active node. If the application does not reliably distinguish operations, a health-aware load balancer can distribute requests and let Vault forward writes, while operators measure the resulting latency.

The `X-Vault-No-Request-Forwarding` header does not disable request forwarding for performance standbys. Do not rely on that header as a routing override. If policy requires disabling the feature, the `disable_performance_standby` configuration setting disables performance mode on the standby and prevents the active node from allowing performance standby connections. Keep that setting consistent across all nodes. A mixed configuration can produce confusing membership and behavior during a restart or failover.

## How it works in practice

Consider a three-node Enterprise cluster behind an internal load balancer. The active node handles writes. Two performance standbys serve local reads for the billing and claims applications. First, verify the nodes report the intended mode:

```sh
vault status
```

On a performance standby, inspect `HA Mode`, `Active Node Address`, and `Performance Standby Node`. The last field should indicate that this node is serving in performance standby mode. Do not infer this only from the server name or load balancer target group.

Next, ensure the internal service registration and load balancer checks select the intended nodes. When Consul service registration is enabled, the documented tag is `performance-standby`. For an HTTP health check, use the `sys/health` endpoint and interpret its response with the load balancer configuration. Verify that TLS verification remains enabled and that the cluster port can reach the active node. Never open the cluster port broadly just to make forwarding work; restrict network paths to the participating Vault nodes and the necessary load balancer.

Then use a test identity and a low-risk read operation to check that the application can reach a standby and receive the expected data. Test a controlled write in a nonproduction namespace and confirm that the request succeeds through forwarding. Compare latency between a read sent directly to a standby and a write sent through the standby. The write should be expected to take longer than a direct request to the active node because it crosses the forwarding connection.

Finally, record the workload split. Track active-node CPU, standby request volume, read latency, write latency, and forwarding errors. If read traffic is not landing on standbys, investigate service discovery tags, health check interpretation, and load balancer target membership. If forwarded writes fail, inspect cluster connectivity and Vault operational logs before changing routing. Increase capacity only after observing that eligible reads, rather than writes or external dependencies, are the limiting factor.

## Comparison

| Behavior | Ordinary HA standby | Performance standby | Performance secondary |
|---|---|---|---|
| Deployment boundary | Node in one HA cluster | Node in one HA cluster | Separate Vault cluster |
| Eligible reads | Normally served by active node | Served locally by standby | Served locally from replicated data |
| Writes to shared state | Active node | Forwarded to active node | Forwarded to performance primary |
| Token and lease model | Cluster-wide HA behavior | Cluster-wide HA behavior | Each cluster manages its own tokens and leases |
| Main purpose | Availability and failover | More read capacity in one cluster | Regional throughput and locality |
| Consistency concern | Active cluster state | Active cluster state via updates | Asynchronous replication can yield stale reads |

Choose the feature that matches the bottleneck. A team seeking failover alone needs HA. A team with excess eligible reads in one cluster may use performance standbys. A team serving clients in distant regions may evaluate performance replication and its separate operational requirements.

## Common pitfalls

- Treating every standby as a read-serving node. Verify the Enterprise performance standby state before routing traffic.
- Sending writes to standbys and assuming they are processed locally. Writes to storage are forwarded to the active node and can be slower.
- Confusing performance standbys with performance secondaries. One is a node in the HA cluster; the other is a separate replicated cluster.
- Using `X-Vault-No-Request-Forwarding` as a performance standby control. Performance standbys do not respect that header as a forwarding disable switch.
- Setting `disable_performance_standby` on only one server. Keep the setting synchronized across the cluster.
- Measuring only total requests. Separate read and write latency to determine whether the feature addresses the actual bottleneck.

## Exam focus

- Decide whether a scenario needs HA failover, local read capacity, or regional performance replication.
- Identify read-only operations as candidates for local service on a performance standby.
- Explain why storage writes go to the active node and can incur forwarding latency.
- Recognize Enterprise licensing and server-to-server connectivity as prerequisites.
- Identify `vault status`, Consul tags, and `sys/health` as ways to verify or route to performance standbys.

## Summary

- Performance standbys are Enterprise HA nodes that serve eligible read-only requests locally.
- A request that changes storage is forwarded to the active node.
- Request forwarding relies on server-to-server cluster communication and mutual TLS.
- Consul tags or health-aware load balancing can route traffic to the performance standby pool.
- Performance standbys scale local reads within one cluster; performance replication serves a different regional use case.
