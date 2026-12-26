---
id: pcd-l-1.1e
exam: gcp-pcd
exam_version: "English exam guide PDF, no version number or date printed"
objective_ids: [gcp-pcd-1.1]
lang: en
title: "Plan regional traffic and data failover together"
summary: "Design traffic splitting and recovery around application placement, data replication, health checks, and failover limits."
origin: ai-draft
sources:
  - url: https://cloud.google.com/load-balancing/docs/load-balancing-overview
    title: "Cloud Load Balancing overview"
    checked: 2026-12-19
    expect: ["A load balancer distributes user traffic", "single anycast IP address"]
  - url: https://cloud.google.com/spanner/docs/instance-configurations
    title: "Spanner instance configurations"
    checked: 2026-12-19
    expect: ["regional", "multi-region"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A travel company runs a booking service in two regions because a regional outage would block ticket sales. A global load balancer can direct users to healthy backends, but the booking database currently has a single-region primary. The operations review identifies a gap: compute can fail over faster than data can be served consistently. The team must align routing, storage, and recovery objectives before advertising multi-region resilience.
:::

## What you need to know

### A global endpoint does not make every dependency global

Cloud Load Balancing distributes requests among configured backends. Global external Application Load Balancers can provide a single anycast IP and route traffic based on the configured policy and backend health. Regional products serve workloads whose scope and topology are intentionally regional. Select a load balancer by protocol, exposure, geography, backend type, and routing features.

A global frontend can route to a healthy application in another region. It cannot make a database available there if the database has no suitable replica or recovery plan. Review the full transaction path: identity, application, cache, database, object storage, key access, and any third-party service. Document the dependencies that must be available for a request to succeed.

### Replication defines the data recovery behavior

Data replication has consistency, replication-lag, and failover implications. A synchronous design may preserve stronger consistency but can add latency or depend on a quorum across locations. An asynchronous replica may be closer to local traffic and support recovery, but recent writes may not yet be present after failover. The right tradeoff depends on the application's correctness rules and recovery point objective.

Spanner offers regional and multi-region instance configurations. The selected configuration determines where data is replicated and the service's availability and latency characteristics. Firestore, Cloud SQL, Cloud Storage, and other services have different replication and recovery models. Do not infer one service's failover behavior from another. Read the specific product's consistency and recovery documentation and test the planned operation.

Define the recovery time objective (RTO), the maximum acceptable time to restore service, and the recovery point objective (RPO), the maximum acceptable data loss measured in time. A design with automatic traffic movement but manual database promotion may have a longer RTO than its load balancer suggests. A design with asynchronous replication may have a nonzero RPO after an abrupt region loss.

### Traffic splitting and failover are different controls

Traffic splitting intentionally sends portions of requests to different revisions or backends. It can support canary releases, gradual migrations, or regional distribution. Failover shifts traffic because a backend is unhealthy or an operator declares an incident. A percentage split can be inappropriate during an outage if it continues sending users to a failed region.

For application releases, use a controlled canary when both revisions are healthy and compatible. For disaster recovery, define health checks that represent user-serving capability, not just process liveness. A backend can answer a health endpoint while unable to reach its database. Avoid checks that create unnecessary load or report temporary dependency blips as a complete regional outage.

| Design element | What it controls | Question to verify |
|---|---|---|
| Global load balancer | Client traffic path | Which healthy backends are eligible for routing? |
| Application region | Compute placement | Can the service start and access required identity and secrets? |
| Database replication | Data availability and recovery point | Are writes current and consistent after failover? |
| Health check | Backend eligibility | Does success mean the application can serve useful requests? |
| Traffic split | Intentional traffic allocation | Is this a release canary or an outage response? |

## How it works in practice

The architect maps every request dependency and labels each one as regional, multi-region, or external. For each data store, the runbook records the replication model, promotion mechanism, expected RPO, and the identity needed to access it. The team runs a failover exercise that includes a region-level failure, not only a process restart.

The exercise first confirms that the secondary application is deployed with the same tested configuration. It checks access to the data replica, secrets, encryption keys, and private network paths. Operators observe the service's health check and verify that the global frontend routes to the intended backend. They test reads and writes with a controlled transaction and confirm the result from the designated data authority.

```text
Failover record
Incident: primary region cannot serve booking requests
Traffic action: mark primary backend unavailable after the incident decision
Data action: follow the database product's documented failover procedure
Validation: create and read a synthetic booking with a unique test key
Recovery: restore primary only after replication and routing are reconciled
```

The team records the time from incident declaration to useful service, plus any data divergence. A load balancer status change is not the end of recovery. The team validates customer-facing reads, writes, idempotency, and reconciliation. It also checks whether requests accepted during a partial outage were retried, duplicated, or lost.

For a canary release, the team uses a separate change plan. It sends a small percentage to the candidate revision, compares latency and errors, and increases the share only after review. The previous revision stays available for rollback. The disaster recovery plan does not reuse a release traffic split as its only recovery control.

Before the recovery exercise, the product owner lists requests that can be replayed and those that cannot. A booking create call uses a unique idempotency key and records which region accepted it. This matters when a client times out during a routing change and retries through the other region. The operators compare the event log with durable database records before closing the incident. They also document whether a user may see a temporary stale read and how the application communicates that state.

:::warning Common pitfalls
- **Assuming global routing provides global data.** Verify every dependency's replication and recovery model.
- **Calling traffic splitting failover.** Release canaries and outage routing serve different purposes.
- **Using a liveness probe as a full service health test.** Check whether the app can serve its critical request path.
- **Failing over before confirming the data authority.** Follow the database's documented promotion process.
- **Testing only compute restart.** Exercise region loss, identity, network, data, and reconciliation together.
- **Assuming a successful response means no lost writes.** Validate RPO and compare durable records.
:::

:::exam-lens Exam focus
- Explain how a global load balancer directs traffic and what it cannot provide.
- Distinguish release traffic splits from health-based failover.
- Compare regional and multi-region data designs using consistency and recovery needs.
- Apply RTO and RPO to a stated failure scenario.
- Include application dependencies and data validation in a failover plan.
:::

:::predict The incident ticket reports: A regional outage leaves the public endpoint reachable, but customers in the affected area cannot complete checkout. The load balancer health view is green, while the database write path reports an increase in errors. Which evidence-led interpretation and next administrative action best separates the competing causes while limiting operational risk?
A green load balancer probe does not establish that the database write path is available; confirm regional write health and replication state before moving traffic. Follow the documented failover procedure, verify destination capacity and idempotent retry behavior, and judge recovery by successful writes and stable errors.
:::

## Case evidence and resolution

A global frontend can route requests, but availability depends on every required backend and data path. The incident team checks which regions serve traffic, where writes are accepted, and whether the database configuration supports the intended regional failure behavior. A healthy frontend probe can pass while a business-critical write dependency fails. The team inspects recent routing changes and database health signals before moving traffic.

One proposal is to send all traffic to another region. That is only safe if the destination has capacity and the database replication and write behavior meet the application contract. Another proposal is to retry every failed write. That can duplicate a transaction if the first attempt committed but its response was lost. The resolution uses the documented failover procedure, checks replication state and application idempotency, and communicates any reduced function. Traffic splitting supports a gradual release; it is not the same as disaster failover. Recovery evidence includes successful writes, replication status, and a stable error rate.

## Summary

- Traffic routing and data replication must be designed as one recovery path.
- Global ingress does not guarantee that data or credentials are available in every region.
- Consistency, replication lag, RTO, and RPO shape failover choices.
- Use separate procedures for controlled releases and regional outages.
- Validate useful reads and writes after routing changes, not only backend health.
