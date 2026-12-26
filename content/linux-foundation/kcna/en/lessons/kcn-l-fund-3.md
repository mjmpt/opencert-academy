---
id: kcn-l-fund-3
exam: kcna
exam_version: Updated KCNA domains and competencies, effective no earlier than 2025-11-24
objective_ids:
- kcn-fund-3
lang: en
title: 'Scheduling: placement constraints'
summary: Choose node placement rules that fit workload requirements without hiding
  capacity problems.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/scheduling-eviction/kube-scheduler/
  title: Kubernetes Scheduler
  checked: '2026-12-12'
  expect:
  - kube-scheduler
- url: https://kubernetes.io/docs/concepts/scheduling-eviction/assign-pod-node/
  title: Assigning Pods to Nodes
  checked: '2026-12-12'
  expect:
  - node affinity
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
A regional health provider runs a Kubernetes cluster for an appointment API and a batch export service. A maintenance ticket requires the API to stay on nodes with a hardware security module, while the export job should use a low-cost pool and may wait for capacity. The team has labeled the nodes, but an engineer proposes hard-coding every Pod to a node name. You need to choose scheduling controls that express the actual requirement and remain workable when nodes are replaced.
:::

## What you need to know

### The scheduler makes a placement decision

The scheduler watches for Pods that have no assigned node. It evaluates feasible nodes against the Pod's resource requests and scheduling constraints, then selects a node. The kubelet on that node takes responsibility for the Pod. A Pending Pod may therefore indicate that no node currently satisfies the constraints or has sufficient requested resources. It does not by itself prove a scheduler failure.

Scheduling is a sequence of filtering and scoring decisions. A hard requirement removes nodes that do not qualify. Preferences influence ranking but leave alternatives eligible. This distinction matters during an incident: a preference can be relaxed by the scheduler, while a required condition can leave a Pod unscheduled until the cluster changes.

The scheduler works from declared Pod information and cluster state. It does not know that a node is "for the database team" unless the cluster expresses that fact through labels and policy. Labels should describe stable properties, such as a hardware class or a zone, rather than a node's current occupant. This makes replacement nodes eligible when they receive the same intended labels.

### Node selectors and affinity express different levels of choice

`nodeSelector` is a compact map of required label key and value pairs. Every pair must match. It is easy to review, but it does not express a preference, set membership, or more flexible operators. Node affinity provides required and preferred terms. Required node affinity is a hard placement condition. Preferred node affinity contributes a ranking preference but does not make other nodes invalid.

Required node affinity uses a set of terms. Each term contains expressions, and expressions within one term must all match. Alternative terms can make a Pod eligible for more than one class of node. This logical structure is a frequent source of mistakes: writing two separate required terms can mean either term may match, while putting two expressions in one term means both are required. Read the rendered manifest as logic, not as a list of independent guarantees.

A node label is not a security boundary by itself. If an untrusted tenant can change labels, it may influence where workloads land. Cluster policy and authorization must protect labels used for isolation. Scheduling expresses placement intent; it does not grant access to data or devices once a Pod is running.

### Taints and tolerations solve the reverse problem

A taint on a node repels Pods unless they have a matching toleration. A toleration allows a Pod to be considered for that node; it does not force the Pod to land there. This is complementary to node selection. A team can taint a scarce accelerator pool to keep general workloads away, then give authorized workloads a toleration and a selector or affinity rule to target that pool.

A common design combines a taint and a label. The taint protects the pool from accidental use by workloads without a toleration. The label gives intended workloads a positive way to select the pool. Relying on only the toleration can leave a workload eligible for ordinary nodes, while relying on only a label does not repel Pods that lack the label constraint.

### Resource requests also constrain placement

A node must have enough allocatable capacity for a Pod's requests, along with satisfying its other filters. A preferred zone cannot compensate for insufficient CPU or memory. Requests are used for placement decisions; observed low utilization does not necessarily mean a node can accept more requested capacity. When a Pod is Pending, inspect its events and requests before weakening a placement rule.

Pod affinity and anti-affinity express relationships to other Pods using label selectors and topology domains. They can support co-location or separation requirements, but broad rules may make scheduling difficult as the cluster grows. Topology spread constraints are suited to distributing matching Pods across defined topology domains. These are different from node affinity, which selects nodes by their own labels.

## How it works in practice

A cluster operator labels a node pool whose nodes have the required hardware. The application deployment uses a required node affinity expression, rather than a node name. The manifest below requires the hardware label and expresses a zone preference. The preferred rule is not a promise that the selected Pod will always land in zone `zone-a`.

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: appointment-api
spec:
  replicas: 3
  selector:
    matchLabels:
      app: appointment-api
  template:
    metadata:
      labels:
        app: appointment-api
    spec:
      affinity:
        nodeAffinity:
          requiredDuringSchedulingIgnoredDuringExecution:
            nodeSelectorTerms:
            - matchExpressions:
              - key: hardware.example.net/hsm
                operator: In
                values: ["present"]
          preferredDuringSchedulingIgnoredDuringExecution:
          - weight: 80
            preference:
              matchExpressions:
              - key: topology.kubernetes.io/zone
                operator: In
                values: ["zone-a"]
      containers:
      - name: api
        image: registry.example.net/appointments:2.4.1
        resources:
          requests:
            cpu: 250m
            memory: 256Mi
```

First confirm that eligible nodes actually carry the expected labels with `kubectl get nodes --show-labels`. Then inspect the Pod and its events with `kubectl describe pod`. A scheduler event that reports no matching nodes points toward labels, affinity logic, taints, or resources. It is better to identify the failing predicate than to remove every constraint.

For a low-cost batch pool, use a separate label such as `workload.example.net/class=batch`, a taint on that pool, and a toleration on the batch workload. Add required affinity when the job must use that pool. If waiting is acceptable, keep the requirement. If the job may use general capacity as a fallback, use a preference and document the cost tradeoff. The workload owner's choice should be explicit.

## Comparison

| Mechanism | Effect on eligibility | Typical use |
|---|---|---|
| `nodeSelector` | Every listed label must match | Simple hard requirement |
| Required node affinity | Nonmatching nodes are filtered out | Hard rule with expressions or alternatives |
| Preferred node affinity | Matching nodes rank more highly | Best effort placement preference |
| Taint and toleration | Taint repels Pods lacking a match; toleration only permits | Reserve a node pool from general workloads |
| Pod anti-affinity or topology spread | Relates matching Pods across topology | Separate replicas or distribute load |

### Reading a placement incident

A useful incident note records the intended condition, the observed condition, and the evidence that connects them. For example, "three API replicas are Pending because only one node has the hardware label, and that node has 300m CPU allocatable after existing requests" is actionable. "The scheduler is broken" is not. Preserve the Pod events and node label output with the ticket. This lets the next operator distinguish a label rollout problem from a capacity problem.

When adding nodes, apply labels and taints through the pool's provisioning process so replacements arrive ready for workloads. A manual label on one node creates an undocumented dependency. During a node rotation, a deployment that relied on that label may stop placing replicas. Treat node metadata as part of the cluster's desired state and review it with the same care as the Pod template.

A required rule is appropriate for a true constraint, such as a device or approved trust boundary. A preference is better when the team wants locality or cost savings but can tolerate fallback. Document who owns that decision. If finance expects batch jobs to stay on discounted capacity, fallback should trigger an alert or an explicit approval rather than silently increasing spend.

:::warning Common pitfalls
- **Treating a toleration as a destination.** It only removes a taint barrier. Add a selector or affinity rule if the Pod must use that pool.
- **Using a node name for a durable hardware requirement.** Node replacement changes names. Select stable labels instead.
- **Confusing required and preferred affinity.** A preferred rule can be ignored to find a feasible node. Use required rules only for true requirements.
- **Misreading node selector terms.** Expressions in one term combine, while multiple terms provide alternatives. Check the Boolean intent.
- **Dropping constraints at the first Pending event.** Check events, labels, taints, and requested capacity first. Relax only the condition that is actually wrong.
:::

:::predict A Deployment has three replicas, yet a new Pod remains Pending. Node dashboards show spare memory, and the Pod event says no nodes match required node affinity. What should the administrator check first, and does adding capacity address the stated blocker?
Compare the Pod’s required node affinity with labels on eligible nodes and inspect scheduler events. The event identifies a placement constraint mismatch. Spare memory and extra nodes do not help unless a node has the required labels or the approved affinity requirement is corrected.
:::

:::exam-lens Exam focus
- Distinguish hard node filters from placement preferences.
- Explain why a toleration permits placement but does not select a node.
- Use labels rather than node names for repeatable placement intent.
- Diagnose Pending Pods by checking predicates, taints, and requests.
:::

## Summary

- The scheduler filters infeasible nodes and ranks the remaining candidates.
- `nodeSelector` and required affinity impose hard placement conditions.
- Preferred affinity influences ranking without guaranteeing a location.
- Taints repel Pods; tolerations permit them but do not target nodes.
- Labels and resource requests must agree with the workload's actual needs.
