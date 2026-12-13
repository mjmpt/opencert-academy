---
id: cnpe-l-003
exam: cnpe
exam_version: Current CNCF CNPE curriculum, unversioned
objective_ids:
- cnpe-1.1
lang: en
title: Design compute capacity and node maintenance
summary: Relate control-plane and node components to workload placement, resource requests, and a safe node maintenance
  sequence.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/architecture/nodes/
  title: Nodes, Kubernetes
  checked: '2026-12-13'
  expect:
  - The scheduler checks that the sum of the requests of containers on the node is no greater than the node's capacity
  - Marking a node as unschedulable prevents the scheduler from placing new pods onto that Node
- url: https://kubernetes.io/docs/concepts/overview/components/
  title: Kubernetes Components, Kubernetes
  checked: '2026-12-13'
  expect:
  - Looks for Pods not yet bound to a node, and assigns each Pod to a suitable node
  - Ensures that Pods are running, including their containers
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

A payroll provider plans a kernel update across its Kubernetes worker fleet. The change ticket asks the platform team to drain one node at a time, but the cluster has little spare CPU and a critical service has only two replicas. The operator must assess capacity, protect availability, and distinguish a scheduling problem from a node agent failure.

## What you need to know

### Cluster and node responsibilities

A Kubernetes cluster has a control plane and worker nodes. The API server exposes the Kubernetes API. The scheduler selects a suitable node for Pods that have not yet been assigned. Controllers keep observed objects moving toward their declared state. On each node, kubelet ensures the assigned Pods and their containers are running, and a container runtime starts containers. `kube-proxy` is optional in modern architectures, since a network implementation may provide the Service proxy function itself.

This split helps operators localize symptoms. If a Pod remains Pending, inspect scheduling events, requests, selectors, taints, and available node resources. If it is assigned but its containers fail, inspect kubelet events, image access, runtime state, and container logs. A node can be Ready while one application fails, and a healthy application on one node does not prove that the control plane can schedule additional replicas.

Nodes report capacity and status to the API. Capacity is the total resource amount advertised by the node. Allocatable is the amount Kubernetes makes available to Pods after system reservations. The scheduler uses resource requests to decide whether a Pod can fit. Requests are not measurements of current consumption. Limits govern runtime ceilings where configured. Poorly chosen requests can waste cluster capacity or leave workloads without a reliable placement guarantee.

### Placement and failure domains

The scheduler considers whether a node satisfies Pod requirements. These can include CPU and memory requests, node selectors, affinity, taints and tolerations, and storage topology. A Pod can remain Pending even when a dashboard shows unused CPU if its request cannot fit on any eligible node or another constraint excludes those nodes. Use events as the starting point, then compare the Pod specification with node allocatable values and labels.

Compute architecture includes failure domains, not only total CPU. If all replicas are placed on a single node or zone, that capacity is a single point of failure. Pod anti-affinity or topology spread constraints can distribute replicas, but strict constraints may also block scheduling when the cluster has too few eligible domains. Balance resilience requirements with available nodes. A platform should make expected replica count, disruption tolerance, and minimum headroom visible to service owners.

Labels and taints serve different purposes. A node label identifies a property that a Pod can select. A taint repels Pods unless they tolerate it. These controls can isolate specialized hardware, operating systems, or reserved workloads, but labels are not a security boundary by themselves. Access to modify node labels and workload placement must be controlled, and sensitive isolation also needs appropriate authorization and policy.

### Maintenance and health

Cordon marks a node unschedulable for new ordinary Pods. It does not evict existing Pods. Drain performs eviction of eligible Pods so the node can be maintained. DaemonSet Pods are typically node-local and tolerate an unschedulable node; a drain may leave them in place. PodDisruptionBudgets can limit voluntary disruptions. A drain can therefore stop when a workload cannot safely lose another replica. Treat that as a signal to resolve availability or maintenance sequencing, rather than forcing eviction without understanding the impact.

Node heartbeats and status help the control plane detect unavailability. A Node that becomes unreachable can be reported with a `Ready` condition of `Unknown`; workload recovery behavior depends on controllers, eviction timing, and storage or application semantics. Do not equate node status with data recovery. A stateful Pod may need a volume available in another location before it can recover elsewhere.

Cloud platforms may replace failed instances through autoscaling or managed node pools. Kubernetes scheduling and cloud instance provisioning are related but separate operations. A pending Pod does not guarantee that a new node will appear; autoscaler configuration, quotas, subnet capacity, and node-pool constraints can prevent scale-out. Platform runbooks should show both the Kubernetes symptoms and the infrastructure signals.

## How it works in practice

Before a maintenance window, the operator captures workload availability and node capacity:

```sh
kubectl get nodes -o wide
kubectl describe node worker-a
kubectl get pods -A -o wide
kubectl get pdb -A
```

The ticket identifies worker-a for a kernel update. The operator confirms that each critical workload has enough healthy replicas and that other eligible nodes have allocatable CPU and memory for the Pods likely to move. They check for local storage, strict node selectors, taints, and disruption budgets. If capacity is insufficient, the team adds or resizes worker capacity first, or schedules a larger window with an approved workload impact.

The ordinary sequence is to prevent new placement, then evict workload Pods gracefully:

```sh
kubectl cordon worker-a
kubectl drain worker-a --ignore-daemonsets
```

The drain command may require additional handling for unmanaged Pods or local data, depending on cluster policy. The operator reviews any error and does not add force options reflexively. A failed drain may indicate a PodDisruptionBudget or a workload that cannot be rescheduled. After identifying and resolving the blocker, the team repeats the drain and observes replacement Pods becoming Ready on other nodes. Once the node is updated and verified, the operator returns it to scheduling:

```sh
kubectl uncordon worker-a
kubectl get nodes
```

For a Pending replacement, inspect its events and constraints:

```sh
kubectl -n payroll describe pod payroll-api-7c9d
kubectl get nodes --show-labels
kubectl top nodes
```

Metrics show current usage when available, while scheduler fit uses requests and allocatable capacity. If current use looks low but scheduling still fails, compare requests, taints, affinity, topology constraints, and free capacity in the eligible nodes. A change to reduce requests should be based on measured behavior and a safe load envelope, not solely on a desire to make the Pod fit.

A useful maintenance record captures node identity, start and end times, drain results, affected workloads, and post-update readiness. If the node is managed by an autoscaling group, coordinate with its lifecycle process so the instance is not replaced unexpectedly during the change. Keep one node unavailable at a time unless the capacity plan explicitly supports a broader operation. After maintenance, compare node conditions and workload replica counts with the pre-change baseline.

### Capacity and placement controls

| Control or signal | What it answers | Operational use |
|---|---|---|
| Requests and allocatable | Can the scheduler fit the Pod? | Diagnose Pending Pods and plan headroom |
| Node selector or affinity | Which nodes are eligible? | Place workloads by capability or topology |
| Taints and tolerations | Which Pods may use a node? | Reserve nodes for selected workloads |
| Cordon | Should new Pods land here? | Prepare a node for maintenance |
| Drain and disruption budget | Can existing Pods leave safely? | Preserve availability during voluntary change |
| Node Ready condition | Is the node reporting healthy status? | Separate node health from application health |

## Common pitfalls

- **Treating a node's CPU total as schedulable capacity.** Compare Pod requests with node allocatable resources.
- **Assuming cordon moves existing Pods.** Cordon only prevents new ordinary placement; drain handles eviction.
- **Forcing a blocked drain without diagnosis.** Check disruption budgets, local data, and replacement capacity first.
- **Using labels as access control.** Restrict who can change labels and add authorization or policy for isolation.
- **Assuming spare measured CPU guarantees scheduling.** Scheduler filters also consider requests and placement constraints.
- **Updating several nodes at once without headroom.** Validate replica spread and recovery capacity before each maintenance step.

## Exam focus

- Identify the scheduler, kubelet, API server, controllers, and runtime roles.
- Explain how requests and allocatable capacity affect scheduling.
- Diagnose Pending Pods using events and placement constraints.
- Distinguish cordon from drain and account for disruption budgets.
- Include topology, failure domains, and storage access in compute architecture decisions.

## Summary

- The control plane selects and coordinates; node components run assigned workloads.
- Scheduling uses requests and eligible-node constraints, not only current utilization.
- Replicas need capacity across failure domains to withstand node maintenance.
- Cordon blocks new placement; drain evicts eligible workloads.
- Maintenance should be staged, observed, and recorded against availability goals.
