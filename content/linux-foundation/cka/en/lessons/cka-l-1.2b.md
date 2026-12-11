---
id: cka-l-1.2b
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-1.2]
lang: en
title: "Managing worker nodes: labels, taints, and node lifecycle"
summary: "Join, label, taint, drain, and remove worker nodes as cluster membership changes."
origin: ai-draft
sources:
  - url: https://kubernetes.io/docs/setup/production-environment/tools/kubeadm/install-kubeadm/
    title: "Installing kubeadm (Kubernetes)"
    checked: 2026-12-11
    expect: ["the command to bootstrap the cluster"]
  - url: https://www.cncf.io/certification/expert/cka
    title: "CKA (CNCF)"
    checked: 2026-12-11
    expect: ["Cluster Architecture, Installation & Configuration", "Troubleshooting"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A worker node fails hardware checks and must leave the cluster without dropping its pods hard. The administrator cords the node to stop new placements, drains its pods to peers, removes it from membership, and labels a replacement node for the GPU workload pool. Node membership lifecycle operations are routine cluster work with sharp edges around voluntary disruption and DaemonSet handling.

## What you need to know

### Joining adds capacity with identity

Workers enrol with the kubeadm join command carrying endpoint, token, and CA hash from the control plane. Each node registers with its hostname, kubelet version, capacity, allocatable resources, and labels including topology facts. Node objects appear in kubectl get nodes before readiness completes. Rejoining a reset node reuses the same command shape with a fresh token. Node identity in Kubernetes is the Node object plus kubelet credentials on the host, so deleting the Node object alone does not clean a mis-joined machine. Reset with kubeadm reset on the host returns it to pre-join state for clean reuse.

Node object plus host kubelet state must agree. Deleting one without the other strands membership.

### Labels describe placement-relevant facts

Labels such as topology.kubernetes.io/zone, node pool roles, and GPU presence drive scheduling through nodeSelectors and affinity. Administrators label nodes for pool identity, environment, and hardware class. kubectl label node updates labels declaratively by key and value. Label consistency across a pool is what makes affinity rules predictable. Unlabelled nodes attract workloads their hardware cannot serve well. Exam tasks label nodes and verify scheduling effects, so label key precision matters more than label volume.

Label pools consistently. Affinity rules are only as good as node labels.

### Taints repel placement until tolerated

A taint with effect NoSchedule prevents new pods from placing on the node unless they tolerate it. PreferNoSchedule is soft guidance. NoExecute evicts running pods not tolerating it. Cordoning a node with kubectl cordon applies the NoSchedule taint used for maintenance. Taints protect special hardware pools from general workloads and protect nodes under repair from new placements. The scenario cordons the failing worker before drain, stopping new arrivals while existing pods finish or move under control.

Cordon is a NoSchedule taint. It stops arrivals, not current workloads.

### Drain moves pods voluntarily and safely

kubectl drain cordons the node, then evicts pods respecting PodDisruptionBudgets, with flags to ignore DaemonSet managed pods and force only where policy allows. Managed workloads recreate elsewhere through controllers, preserving availability within PDB limits. Bare pods not owned by controllers warn by design, because nothing recreates them. After drain, deleting the Node object and resetting the host completes removal. Replacement capacity joins, labels, and accepts placements. The sequence cordon, drain, verify, remove, replace is the graded lifecycle dance exam tasks simulate.

Drain respects PDBs and warns on bare pods for good reasons. Read the warnings before forcing.

Verification means reading cluster state back through a second command rather than remembering the apply you issued. For the failing worker retirement, describe the object with kubectl get and kubectl describe, then check the fields that grade the task: image, replicas, ready count, endpoints, bindings, or conditions. Watch rollout and readiness settle instead of assuming the API accepted equals the cluster converged, because controllers reconcile asynchronously and exam snapshots wait for ready state. Check neighbours too: a Service with the wrong selector, a PVC bound to the wrong PV, or a NetworkPolicy selecting the wrong pods all pass apply while failing behaviour. Record the exact kubectl output with timestamps in the ticket, since on a performance exam the controller-visible state is the only evidence that counts, and behaviour after your fix is what the grader simulates. Treat the failing worker retirement as a convergence problem rather than a single command: the API server accepting your manifest is the starting pistol, not the finish line, because controllers, kubelets, and cloud integrations each need their own reconciliation passes before the desired state becomes observable behaviour. Build second-source checks matched to the object type. Deployments converge through ReplicaSet counts and rollout status. Services prove themselves through DNS answers and endpoint slices, never through Service YAML alone. Storage claims prove themselves through Bound status and successful pod mounts in sequence. Nodes prove themselves through conditions returning to Ready with kubelet logs free of the original fault. When two sources disagree, the controller-visible runtime state wins over configuration intentions, and the fix belongs at the source layer feeding the mistaken view. Record command output with timestamps in the ticket, enrol a peer to reproduce your checks without your narration, and only then declare completion. That discipline converts lucky applies into defensible operations, and on a timed performance exam it also stops the most expensive failure mode of all: moving to the next task while the previous one quietly never converged. Under time pressure, run the fastest read-only proof first and the slowest convergence watch second, so partial progress is banked in evidence before the clock forces a decision about where attention earns the most marks.

## How it works in practice

Retire a failing worker cleanly and bring a labelled replacement into service.

1. Cordon the failing node and confirm schedulable state changes.
2. Drain pods with disruption budget respect and handle DaemonSet pods explicitly.
3. Verify the node empties, delete the Node object, and reset the host with kubeadm reset.
4. Join the replacement node with a fresh token.
5. Label the replacement for its pool and verify Ready state with capacity.

```bash
kubectl get nodes
kubectl cordon node3
kubectl drain node3 --ignore-daemonsets --delete-emptydir-data
kubectl get pods -A --field-selector spec.nodeName=node3
kubectl delete node node3
kubectl label node node4 pool=gpu disktype=ssd
kubectl describe node node4 | head -30
```

Cordon stops new placements before drain moves existing work, PDBs guard availability during eviction, and bare pod warnings surface instead of silent loss. Deleting the Node object after emptying completes membership removal, while labelling the replacement shapes placement from day one. Describe output proves taints, conditions, and capacity together.

| Operation | Effect on scheduling | Effect on running pods |
|---|---|---|
| cordon | NoSchedule taint applied | None, pods keep running |
| drain | Evicts within PDB limits | Pods move to other nodes |
| delete node | Membership removed | None if already drained |
| label node | Placement targeting enabled | None immediate |

## Common pitfalls

- **Deleting nodes before draining.** Pods die hard instead of rescheduling. Cordon and drain first.
- **Forcing drains past PDBs.** Availability guarantees exist to be respected. Read eviction refusals.
- **Ignoring bare pod warnings.** Nothing recreates them. Migrate or accept loss explicitly.
- **Unlabelled replacement pools.** Workloads avoiding or hitting wrong nodes follow. Label at join time.
- **Resetting without deleting the object.** Host and cluster disagree on membership. Complete both sides.

## Exam focus

- Join workers with tokens and certificate pinning.
- Label nodes for placement pools consistently.
- Cordon and drain nodes respecting disruption budgets.
- Remove and replace nodes completing host and cluster sides.

## Summary

- The failing worker retirement comes first: read current cluster state before changing anything.
- **Joining adds capacity with identity**: Workers enrol with the kubeadm join command carrying endpoint, token, and CA hash from the control plane.
- **Labels describe placement-relevant facts**: Labels such as topology.
- **Taints repel placement until tolerated**: A taint with effect NoSchedule prevents new pods from placing on the node unless they tolerate it.
- **Drain moves pods voluntarily and safely**: kubectl drain cordons the node, then evicts pods respecting PodDisruptionBudgets, with flags to ignore DaemonSet managed pods and force only where policy allows.
- Prove controller-visible state with describe output and ready counts, not apply success alone.
