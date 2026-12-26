---
id: pcd-l-1.1c
exam: gcp-pcd
exam_version: "English exam guide PDF, no version number or date printed"
objective_ids: [gcp-pcd-1.1]
lang: en
title: "Plan latency, capacity, and safe traffic changes"
summary: "Use placement, load balancing, caching, resource limits, and gradual rollouts to meet performance and cost goals."
origin: ai-draft
sources:
  - url: https://cloud.google.com/load-balancing/docs/load-balancing-overview
    title: "Cloud Load Balancing overview (Google Cloud)"
    checked: 2026-12-19
    expect: ["A load balancer distributes user traffic", "single anycast IP address"]
  - url: https://cloud.google.com/run/docs/configuring/session-affinity
    title: "Set session affinity for services (Google Cloud)"
    checked: 2026-12-19
    expect: ["route sequential requests from a client to the same Cloud Run revision instance", "traffic splitting"]
  - url: https://cloud.google.com/run/docs/rollouts-rollbacks-traffic-migration
    title: "Rollouts, rollbacks, and traffic migration (Google Cloud)"
    checked: 2026-12-19
    expect: ["Gradual roll out for revisions", "percentages must add up to 100"]
  - url: https://cloud.google.com/memorystore/docs/redis
    title: "Memorystore for Redis documentation (Google Cloud)"
    checked: 2026-12-19
    expect: ["Memorystore for Redis"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A ticketing company sees slow page loads before major event releases. The product team wants to add instances, keep repeat reads fast, and ship a new checkout revision without exposing every buyer to an untested change. The change review also requires a documented way to return traffic to the previous version and evidence that growth will not overload the database.
:::

## What you need to know

### Diagnose latency by layer

Start with the path from client to response: DNS and network, load balancer, compute instance, application dependency, and datastore. Measure each segment where possible. A slow overall request may come from a cold start, queueing, an expensive application operation, a saturated connection pool, or a distant dependency. Scaling the web tier only helps when that tier is the constraint.

Geographic placement affects network round trips. Put compute near the users or data that dominate the workload, subject to data residency and service availability requirements. A region can include multiple zones, but a multi-zone service does not automatically protect against a region outage. A global load balancer can route clients to healthy regional backends, but the application needs a data plan that lets those backends serve consistent and useful responses.

Cloud Load Balancing distributes user traffic across application instances. Global proxy load balancers can use one anycast IP to reach backends in multiple regions and can shift traffic when backends become unhealthy. Regional and internal products meet different scope and exposure needs. Layer 7 routing can use HTTP request attributes, while Layer 4 forwarding routes network traffic at a lower layer. Define whether the requirement is internet access, private access, regional control, HTTP path routing, or multi-region failover before selecting a product.

### Use caches for repeated reads, not as the source of truth

A cache can reduce repeated datastore reads and improve response time when the same values are requested often. Memorystore is a managed in-memory data store that applications can use for caching. Cache design includes a key, expiry or invalidation policy, maximum size, and behavior on a miss or an unavailable cache. Decide which values are safe to serve briefly after they change. A cache can return stale data, and a cache outage can move load back to the primary datastore.

Session affinity routes sequential requests from a client to the same Cloud Run instance when possible. This can improve reuse of in-memory cached content. It does not make local memory durable or shared. An instance can stop, and traffic can move elsewhere. Affinity can also interact with traffic splitting and cause observed proportions to differ from a simple random distribution. Avoid using it as a substitute for shared session storage.

### Set capacity from measurements and dependency budgets

Estimate workload demand from representative load tests: request rate, concurrency, CPU and memory use, response latency, and error rate. Then compare compute capacity with downstream limits. For example, each application instance may open several database connections. Increasing instances can multiply the total connections and exhaust a database pool even while the application CPU looks healthy.

Set minimum capacity only when startup latency or a known baseline requires it. Bound maximum instances when downstream services have a finite safe capacity or when cost must have a ceiling. Configure memory and CPU from measurements rather than copying a larger service's values. Review per-request cost, idle capacity, storage, network egress, and cache footprint. Autoscaling can lower unused compute, but it does not guarantee a lower total bill if each request performs more expensive work or sends more data.

### Release with controlled traffic and rollback

Cloud Run creates an immutable revision for a deployment or configuration change. You can direct no traffic to a new revision first, then assign a small percentage and increase it after reviewing telemetry. Keep the previous revision available as a rollback target until the new version is accepted. A rollback is only safe if the new revision did not make incompatible data changes or irreversible external actions.

GKE deployments can also use progressive rollout approaches, but Kubernetes workload configuration and release tooling determine the behavior. In either platform, compare the new revision with the baseline using the same measurements: successful requests, latency, resource saturation, and errors. A traffic split helps test a candidate against real traffic, but does not replace automated tests or safe data migration.

| Control | Helps with | Does not guarantee |
|---|---|---|
| Global load balancing | Entry point, routing, regional distribution, unhealthy-backend avoidance | Correct application data replication or recovery logic |
| Cache | Repeated-read latency and datastore load | Fresh data or durable state |
| Maximum instance count | Capacity ceiling and protection for dependencies | Adequate application capacity during a spike |
| Session affinity | Reusing per-instance state for a client when possible | Durable sessions or even distribution across revisions |
| Gradual traffic split | Limiting initial exposure and comparing revisions | Safe schema changes or absence of all regressions |

## How it works in practice

Before a checkout release, establish a baseline from the existing revision. Record request latency, checkout error rate, instance count, database connection use, and cache hit behavior during a representative load interval. Deploy the new revision without sending general traffic to it. Run a synthetic transaction against its tagged URL if the service configuration supports that testing path.

Then route a small share of production traffic to the new revision and watch the same signals. Increase the share only after the error rate and latency remain inside the team's release thresholds. If errors increase, route traffic back to the previous revision and inspect traces and logs for the failing dependency. Preserve the previous revision and compare its configuration with the candidate.

```bash
# Deploy a revision without assigning general traffic.
gcloud run deploy checkout \
  --image=us-central1-docker.pkg.dev/store-prod/apps/checkout:v42 \
  --region=us-central1 \
  --no-traffic

# Move 5 percent to the candidate after smoke checks.
gcloud run services update-traffic checkout \
  --region=us-central1 \
  --to-revisions=checkout-v42=5,checkout-v41=95

# Roll back traffic if the release signals cross their thresholds.
gcloud run services update-traffic checkout \
  --region=us-central1 \
  --to-revisions=checkout-v41=100
```

Before using these commands, confirm the actual revision names from the deployment output and console. Traffic percentages must sum to 100. If the service uses session affinity, account for cookie-based routing when interpreting the split. Finally, test the database connection budget at maximum instance count. A gradual release does not prevent every instance from opening connections when the candidate revision scales.

:::warning Common pitfalls
- Adding instances before proving the application tier is the bottleneck. Use latency and saturation data to locate the constrained dependency.
- Treating a cache as durable storage. Keep authoritative data in the appropriate datastore and define cache invalidation.
- Expecting session affinity to preserve session state after an instance stops. Store important session data in a shared durable service.
- Ignoring the connection multiplication caused by application autoscaling. Set instance caps from the downstream budget.
- Assuming a global load balancer makes a single-region datastore resilient. Design and test data replication and failover separately.
- Shifting traffic back without checking schema compatibility. Rollback code may not understand data written by the new revision.
:::

:::exam-lens Exam focus
- Identify whether latency is caused by network placement, compute saturation, or a dependent service.
- Choose global, regional, external, and internal load balancing from client access and routing requirements.
- Explain cache value and consistency trade-offs, and distinguish affinity from durable session storage.
- Set instance and resource bounds from load testing and downstream capacity.
- Use gradual traffic assignment and a tested rollback plan while monitoring service signals.
:::

:::predict The incident ticket reports: After a release, p95 latency rises from 220 ms to 1.4 seconds for one endpoint. The load balancer reports healthy backends, cache hit rate falls, and database query duration remains near its prior baseline. Which evidence-led interpretation and next administrative action best separates the competing causes while limiting operational risk?
The drop in cache hits is a stronger lead than the healthy load balancer or unchanged database query time, but the release is not proven to be the cause. Compare route and revision latency, inspect cache keys and session behavior, then shift a small amount of traffic to the prior revision and use the measured result to decide on rollback.
:::

## Case evidence and resolution

The evidence points toward a request path or release-specific behavior, but it does not prove a load balancer fault. The on-call compares latency by revision, route, region, and dependency, then checks whether the affected code changed cache keys or session handling. Healthy backend checks only establish that configured health criteria pass. A lower cache hit rate can increase application work even when database query duration is stable, for example if more requests execute several individually fast queries.

A competing explanation is that affinity loss sends users to different instances. The team verifies whether the application relies on local session state and whether session affinity is configured. It treats affinity as a routing behavior, not durable session storage. A small traffic shift to the prior revision provides a controlled comparison. If latency follows the new revision, rollback is justified; if it follows a region or dependency instead, the incident owner investigates that boundary. The team records route-level latency, cache behavior, error rate, and rollback criteria so the next change can be judged against the same evidence.

## Summary

- Measure the request path before changing capacity.
- Load balancing routes traffic; it does not design data replication for you.
- Caches reduce repeated reads but introduce freshness and failure behavior to manage.
- Instance limits protect cost and dependencies when based on measured budgets.
- Gradual rollout reduces exposure, and rollback depends on compatible data and side effects.
