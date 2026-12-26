---
id: cnpe-l-006
exam: cnpe
objective_ids:
- cnpe-1.2
lang: en
title: Scale capacity with demand
summary: Coordinate workload and node scaling while controlling spare capacity and service risk.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/cluster-administration/node-autoscaling/
  title: Node Autoscaling
  checked: '2026-12-13'
  expect:
  - Node Autoscaling
- url: https://kubernetes.io/docs/concepts/workloads/autoscaling/
  title: Autoscaling Workloads
  checked: '2026-12-13'
  expect:
  - Autoscaling Workloads
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current CNCF CNPE curriculum, unversioned
---

:::brief Scenario
A media platform launches a live event and expects a sharp traffic spike. Its application can add replicas, and the cloud cluster can add nodes, but both actions take time. After the event, capacity must contract without evicting critical work or leaving costly nodes idle. The platform engineer must plan scaling as a chain of workload demand, scheduling, and infrastructure response.
:::

## What you need to know

### Workload scaling and node scaling solve different problems

Horizontal workload autoscaling changes the number of Pods. It responds to application demand or a selected metric. Node autoscaling changes cluster compute capacity. It reacts when Pods cannot be scheduled or when existing nodes can be consolidated safely. Adding replicas does not create node capacity by itself. Adding nodes does not create useful application replicas by itself.

The two control loops interact. A rise in requests can cause a workload autoscaler to create Pods. If the scheduler cannot place them, node autoscaling may provision nodes that fit. Provisioning delay matters. If traffic arrives faster than nodes become ready, the service needs headroom, queueing, or another mitigation. Scale-down also takes coordination. A node should not be removed if its Pods cannot be relocated while respecting disruption constraints and available capacity.

### Right-size the scaling inputs

Requests influence whether a Pod fits on a node. Incorrect requests can make a cluster appear full prematurely or cause workloads to be packed too tightly. Limits can protect a node from a container, but CPU throttling or memory termination can degrade service. Scaling thresholds should be based on signals that correlate with the service's bottleneck. CPU is useful for CPU-bound services. Queue depth or request latency may be better indicators for other systems, provided the metric pipeline is reliable.

Capacity planning should include fixed system workloads, DaemonSets, reserved node capacity, topology constraints, and storage placement. A node with enough nominal CPU may still be unusable if a Pod requires a label, zone, volume, or accelerator that the node lacks. The autoscaler can only choose from capacity options allowed by cluster configuration and workload constraints.

### Cost and reliability are joint objectives

Keeping spare capacity has a cost but can absorb bursts and maintenance. Removing every idle node may increase response time during a sudden demand increase. Set a minimum capacity that supports baseline availability and define a maximum that protects against runaway growth. The right buffer depends on workload demand patterns and recovery objectives, not a universal percentage.

| Mechanism | Changes | Typical trigger | Cost concern |
|---|---|---|---|
| Horizontal Pod Autoscaler | Replica count | Resource or custom metric | More replicas can require more nodes |
| Node autoscaler | Node count or selection | Unschedulable Pods or consolidation | New nodes have provisioning and idle cost |
| Vertical resize | Per-Pod resource request or limit | Capacity profile changes | Larger requests can reduce packing density |
| Manual capacity reservation | Available baseline | Planned event or maintenance | Spare resources may remain unused |

## How it works in practice

Before a major event, the team estimates concurrent requests from prior events and tests the service with a controlled load test. It checks replica startup time, node provisioning time, and whether the workload can spread across zones. It verifies that the node pool can supply the needed shape and that quotas allow the expected increase. The change ticket records a maximum replica count, node ceiling, owner, and rollback plan.

During the event, operators watch both application and infrastructure signals. A rise in replicas with pending Pods suggests the workload loop is ahead of available nodes. A rise in nodes without improved latency may mean the bottleneck is elsewhere, such as a database or external dependency. They avoid manually increasing every layer until dashboards show where requests are waiting.

After the event, scaling down should be gradual enough to preserve availability. Confirm that workload replicas have fallen and that nodes no longer host critical or non-evictable Pods. Check whether consolidation moves workloads without violating disruption budgets. Review actual peak and duration against the forecast, then adjust future baseline and scaling policy through the normal review process.

For a routine diagnostic, inspect Pod placement and events:

```sh
kubectl get pods -n media
kubectl describe pod -n media media-api-7c9f
kubectl get nodes
```

The commands provide state and event context, not a complete cost report. Correlate timestamps with node metrics and cloud billing. Record why a Pod was unschedulable and whether the selected node capacity resolved the issue. If it did not, investigate constraints instead of repeatedly raising the node maximum.

### Worked case: prepare a live-event capacity envelope

The media team expects an event to drive 240 requests per second to an API tier. A load test shows that one healthy Pod can sustain about 40 requests per second while meeting the service's latency objective. The initial replica estimate is therefore six Pods at that tested operating point. The team does not treat six as a guaranteed safe count: the test must include the same request mix, downstream dependencies, and failure conditions expected during the event. It also sets a separate resilience allowance so that the loss of one Pod does not immediately put the service above the tested rate. The allowance is recorded as a planning decision, not a Kubernetes default.

Next, the platform engineer translates the replica plan into schedulable capacity. Each Pod's CPU and memory requests are multiplied by the planned replica count, then compared with node allocatable resources after system reservations and DaemonSets. The calculation is repeated for each required zone and node shape. A cluster with sufficient aggregate CPU may still fail to place a Pod if a volume is zone-bound or the Pod has a node selector that excludes available machines. The engineer checks these constraints in staging by creating representative Pods and reviewing scheduler events before relying on node autoscaling.

The timing plan separates application startup from infrastructure provisioning. If the service needs six additional replicas and new nodes take several minutes to be available, a reactive scale-up may arrive after traffic peaks. The team schedules a pre-event buffer where operationally appropriate, confirms node-pool quotas, and checks that the node autoscaler can select a compatible shape. It leaves the workload autoscaler enabled so that real demand can still adjust replica count. A manual pre-scale is not considered proof that automatic recovery works, so the change record includes a test of the normal unschedulable-Pod path in a safe environment.

During the event, the dashboard shows request rate, latency, replica count, Pending Pods, node count, and the time of each scale action. If replicas rise but remain Pending, the application scaling loop has requested work that the scheduler cannot place; node capacity or placement constraints need investigation. If nodes appear but latency does not improve, the bottleneck may be the database, an external API, or a saturated network path. The team avoids raising both replica and node limits repeatedly without identifying which resource is constrained. It also watches for a scaling feedback loop in which more Pods increase downstream pressure and worsen latency.

After the event, the engineer does not immediately remove every idle node. They confirm that demand has fallen, that workload replicas have stabilized, and that remaining Pods can be moved without violating the service's availability plan. The node autoscaler may consolidate or remove nodes only when its configured rules and cluster state allow it. Operators review disruption constraints and workload placement before any manual drain. They compare forecast and actual peak, duration, node provisioning delay, and total cost. The next event plan can then adjust its buffer based on evidence rather than an arbitrary percentage.

### Diagnostic follow-up: locate the event bottleneck before scaling another layer

During the event, request rate rises and API replicas increase. Some replicas remain Pending while node count has not changed. Inspect the Pending events, eligible-node capacity, node-pool quota, and compatibility of the requested node shape. This is evidence that workload scaling is ahead of placement capacity, but it does not prove that more nodes will solve every latency issue. Check whether selectors, zone-bound storage, taints, or affinity exclude otherwise available nodes before raising the node maximum.

If nodes are added and the Pods become Ready but latency remains high, compare database and external dependency signals, network path, and request queue behavior. More API replicas can add pressure to a downstream system. If neither replicas nor nodes increase but latency rises, inspect the application and dependency signals before making scaling limits larger. Keep the dashboard's timestamps aligned so the team can compare requests, scale actions, pending state, latency, and node changes.

After the event, compare forecast and actual peak, duration, node provisioning delay, and total cost. Save the test workload profile and the assumptions used for the replica estimate. Update the next event envelope only through the normal review process, and keep the resilience allowance tied to measured service behavior rather than an arbitrary universal value.

:::predict API replicas increase, several remain Pending, and node count is unchanged during a traffic spike. What should be checked before raising the node maximum, and what different cause should be considered if new nodes arrive but latency does not improve?
Check Pending events, eligible capacity, quota, node shape, selectors, taints, affinity, and storage topology first. If new nodes arrive but latency remains high, investigate the database, external dependency, network, or application bottleneck rather than repeatedly increasing node capacity.
:::

:::warning Common pitfalls
- Treating Pod autoscaling as infrastructure scaling. Check both control loops.
- Assuming nominal node capacity is schedulable capacity. Account for requests and constraints.
- Scaling on a metric unrelated to the bottleneck. Validate it under load.
- Removing all spare capacity after a peak. Preserve the baseline needed for recovery.
- Raising node limits without checking quotas and cost controls.
:::

:::exam-lens Exam focus
- Distinguish workload replica scaling from node scaling.
- Explain why unschedulable Pods can trigger additional node capacity.
- Identify constraints that prevent a new node from fitting a workload.
- Balance cost, recovery time, and baseline availability.
:::

## Summary

- Workload and node autoscalers act on different resources.
- Requests and placement constraints shape usable capacity.
- Provisioning and startup delay require planning for bursts.
- Scale-down must respect workload availability and relocation.
- Use application signals and billing evidence to evaluate outcomes.
