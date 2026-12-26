---
id: pcd-l-3.2c
exam: gcp-pcd
exam_version: "English exam guide PDF, no version number or date printed"
objective_ids: [gcp-pcd-3.2]
lang: en
title: "Scale GKE workloads with resource-aware autoscaling"
summary: "Use Horizontal Pod Autoscaling with accurate resource requests and enough cluster capacity to handle changing demand."
origin: ai-draft
sources:
  - url: https://cloud.google.com/kubernetes-engine/docs/concepts/horizontalpodautoscaler
    title: "Horizontal Pod Autoscaling in GKE"
    checked: 2026-12-19
    expect: ["Horizontal Pod Autoscaling", "resource requests"]
  - url: https://kubernetes.io/docs/tasks/run-application/horizontal-pod-autoscale/
    title: "Horizontal Pod Autoscaling"
    checked: 2026-12-19
    expect: ["HorizontalPodAutoscaler", "CPU utilization"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A retail inventory API receives predictable weekday traffic and large bursts during sales. The Deployment has a fixed replica count, so capacity is wasted overnight and requests queue during a promotion. The platform team adds Horizontal Pod Autoscaling, but its first configuration never scales because container CPU requests are missing. The team corrects resource declarations and checks both Pod and node capacity.
:::

## What you need to know

### Horizontal Pod Autoscaling changes replica count

The Horizontal Pod Autoscaler (HPA) adjusts the desired number of replicas for a workload based on observed metrics and a configured target. CPU utilization is commonly expressed relative to the CPU request for the container. If the request is absent, CPU utilization cannot be interpreted as expected, and the autoscaler may not calculate the target as intended.

HPA changes the number of Pods, not the size or number of cluster nodes by itself. If the cluster lacks room to place new Pods, they can remain pending. A cluster autoscaler or Autopilot capacity behavior addresses node capacity separately. The complete scaling path includes metric availability, Pod replica targets, scheduler placement, container startup, and downstream capacity.

Choose min and max replicas based on service-level requirements, cost, and dependency limits. A low maximum can leave a workload underprovisioned. A high maximum can overload a database or external API. Set the target metric from load tests and production behavior. CPU may be a poor proxy for a workload that is blocked on I/O or queue depth, so consider custom or external metrics when supported and appropriate.

### Requests influence both scheduling and utilization targets

CPU and memory requests guide scheduling and resource accounting. CPU limits can throttle a container. Memory limits can cause termination if exceeded. Measure under representative concurrency and payloads. If CPU requests are set far too low, reported utilization may rise quickly and trigger unnecessary scaling. If they are set too high, the cluster may consider the Pods underutilized and schedule fewer workloads per node.

The HPA control loop uses metrics with some observation delay. Scaling is not instantaneous. Configure startup and readiness so new replicas do not receive traffic before ready. For queue-driven work, define a backlog target that reflects processing time and downstream limits. Monitor pending Pods, unschedulable events, queue age, and application latency in addition to replica count.

### Autoscaling can amplify downstream pressure

More replicas can increase database connection count and API calls. Set maximum replicas and per-Pod pools so the worst-case aggregate stays within dependency capacity. Use a queue or rate limiter when downstream capacity is lower than incoming demand. Autoscaling the caller does not make a fixed-capacity downstream service scalable.

Scale down also needs consideration. If a workload processes stateful work or has long-running requests, abrupt reduction can interrupt tasks. Use graceful termination and queue acknowledgment semantics. Stateless request handlers are easier to scale horizontally than processes with in-memory session state. Store session or job state in an external service.

| Control | Scales | It does not directly scale |
|---|---|---|
| HPA | Pod replica count | Node capacity or database throughput |
| Cluster autoscaler | Node pool capacity | Application replica target |
| Cloud Run autoscaling | Service instances | External dependency capacity |
| Queue or rate limiter | Work intake and backlog | Total processing capacity |

## How it works in practice

The team load-tests the inventory API and identifies a CPU request that reflects typical work. It sets an HPA minimum for baseline availability and a maximum that respects database connections. The cluster has a scaling policy for node capacity, and the application connection pool is bounded per Pod. A dashboard displays desired and ready replicas, pending Pods, CPU, request latency, and database connection use.

```yaml
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: inventory-api
  namespace: retail
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: inventory-api
  minReplicas: 3
  maxReplicas: 18
  metrics:
    - type: Resource
      resource:
        name: cpu
        target:
          type: Utilization
          averageUtilization: 65
```

The replica counts and target are illustrative. The team confirms the GKE metric pipeline is available and the Deployment declares CPU requests. It tests a load increase and verifies that HPA changes desired replicas, the scheduler places Pods, and readiness completes before traffic rises. It also checks that the database remains below its connection ceiling.

When traffic drops, the team observes scale-down behavior and confirms in-flight requests complete safely. If the workload has a backlog, it checks that queue age decreases rather than merely that CPU drops. When a Pod cannot schedule, the operator investigates node resources and quotas instead of raising the HPA target blindly.

The autoscaler needs metrics that reflect the work the application performs. A CPU metric can be misleading for a service that mostly waits for database responses, and a queue backlog may better represent demand. Custom or external metrics add configuration and monitoring requirements, so use them only when their semantics are clear and the metric pipeline is reliable. A missing metric should be visible as an autoscaling problem rather than interpreted as zero load.

Coordinate HPA with Deployment rollout settings and disruption constraints. During a rollout, the controller may create extra Pods beyond the desired count depending on the update strategy. Include that temporary capacity when evaluating quotas and downstream connections. A node pool or Autopilot capacity limit can also prevent scheduling the requested replicas. Operators should alert on pending Pods and insufficient resource events before customers see sustained latency.

For a queue consumer, scaling should consider queue age and processing time. A backlog of many tiny tasks differs from a few large tasks. If each Pod takes a long time to start, scaling only after a large backlog forms can miss the service objective. Use load tests to estimate how quickly replicas become ready and how much throughput each replica sustains. Keep the target achievable without saturating the downstream database.

### Resolve the competing evidence

Desired replicas rise from six to twelve, but four Pods remain pending and database connections near their ceiling. HPA responds to demand, while scheduler and dependency capacity remain separate constraints. Inspect pending events, node allocatable resources, quotas, and metric freshness. Calculate aggregate connection pools at the maximum. If placement is constrained, address capacity or requests; raising replica maximum alone cannot schedule Pods. If the database is constrained, cap replicas or reduce per-Pod pools and control intake. Compare queue age and latency with replica readiness time. Replica count alone cannot show whether capacity serves work or adds pressure.

Scale tests should include a sudden increase and a gradual decline. Observe desired and ready replicas, pending Pods, queue age, latency, and downstream saturation. This evidence reveals whether the chosen metric and limits match actual service behavior.

:::warning Common pitfalls
- **Omitting CPU requests.** Set requests so utilization targets can be calculated.
- **Assuming HPA adds nodes.** Check cluster capacity and autoscaler behavior separately.
- **Setting an unlimited or excessive replica maximum.** Protect databases and APIs from aggregate demand.
- **Scaling on CPU when work is queue-bound.** Select metrics that reflect the real bottleneck.
- **Ignoring readiness and startup time.** New replicas must be ready before carrying traffic.
- **Reviewing replica count alone.** Include pending Pods, latency, backlog, and dependency pressure.
:::

:::predict HPA raises replicas, but Pods are pending and database connections near capacity. Increase maxReplicas?
Not before checking placement limits, metrics and aggregate dependency pressure.
:::

:::exam-lens Exam focus
- Explain how HPA uses metrics and resource requests to change Pod count.
- Distinguish Pod autoscaling from cluster capacity scaling.
- Select a bounded replica range and target metric.
- Account for downstream connection and request budgets.
- Diagnose pending Pods and slow scale-up using scheduler and readiness signals.
:::

## Summary

- HPA adjusts replicas based on observed metrics and configured targets.
- CPU utilization requires meaningful CPU requests.
- Node capacity and Pod scaling are separate control loops.
- Bound replica growth to protect downstream systems.
- Monitor ready replicas, pending Pods, latency, and queue backlog together.
