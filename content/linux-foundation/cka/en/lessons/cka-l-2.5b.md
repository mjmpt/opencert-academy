---
id: cka-l-2.5b
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-2.5]
lang: en
title: "Affinity, anti-affinity, and taints for placement control"
summary: "Steer scheduling with node selectors, affinity rules, pod anti-affinity, and taints with tolerations."
origin: ai-draft
sources:
  - url: https://kubernetes.io/docs/concepts/cluster-administration/networking/
    title: "Cluster Networking (Kubernetes)"
    checked: 2026-12-11
    expect: ["networking"]
  - url: https://kubernetes.io/docs/concepts/workloads/controllers/deployment/
    title: "Deployments (Kubernetes)"
    checked: 2026-12-11
    expect: ["Create a Deployment to rollout a ReplicaSet"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

All three API replicas land on one node, and a single node failure drops the service. Meanwhile GPU jobs compete with general workloads on the same nodes. The administrator spreads replicas with preferred anti-affinity, and taints GPU nodes so only tolerating GPU pods schedule there. Placement control completes the scheduling competency pair with resource limits.

## What you need to know

### Node selectors and affinity choose nodes

nodeSelector pins pods to nodes carrying exact label values. Node affinity expresses richer rules: requiredDuringScheduling rules are hard constraints, preferredDuringScheduling are weighted preferences. Operators In, NotIn, Exists, and Gt cover pool and topology targeting. Topology keys such as zone enable spreading across failure domains. The scenario uses preferred zone affinity so replicas spread when possible without blocking placement when topology is constrained. Required rules protect hardware pools absolutely; preferred rules guide softly during scarcity.

Required affinity constrains. Preferred affinity guides. Choose strength deliberately.

### Pod anti-affinity spreads replicas

Pod anti-affinity discourages or forbids pods sharing a node or topology domain with matching labelled pods. Required anti-affinity guarantees spread where topography allows, risking Pending when impossible. Preferred anti-affinity with weights spreads opportunistically. The administrator prefers anti-affinity across hostname for API replicas, accepting co-location only under pressure. TopologyKey variations spread across zones for stronger failure tolerance. Exam tasks verify replica distribution across nodes after applying affinity, a visible scheduling outcome easy to grade.

Spread replicas by hostname or zone according to failure tolerance needed.

### Taints repel pods lacking tolerations

Node taints with NoSchedule repel pods unless they carry matching tolerations. GPU nodes tainted gpu=true:NoSchedule accept only GPU jobs tolerating the taint. Control plane taints keep workloads off masters by default. PreferNoSchedule softens repulsion. NoExecute additionally evicts running non-tolerating pods. Taints and tolerations form contracts between node pools and workloads. The scenario taints the GPU pool and adds tolerations only to GPU jobs, ending general workload squatting on scarce accelerators.

Taints are opt-in gates. Tolerations are the keys workloads present.

### Placement debugging reads events and reasons

Unschedulable pods carry FailedScheduling events itemising affinity, taint, and resource reasons per node. kubectl describe pod shows the aggregated failure calculus. Overconstrained required rules cause Pending storms during node loss. The administrator relaxes preferred rules when zones shrink rather than deleting deployments. Scheduling literacy means reading why, not just that pods pend. CKA tasks engineer placement outcomes and debug constraints, so event fluency is directly graded knowledge.

FailedScheduling events itemise every violated rule. Read them before relaxing.

Verification means reading cluster state back through a second command rather than remembering the apply you issued. For the single node replica pileup, describe the object with kubectl get and kubectl describe, then check the fields that grade the task: image, replicas, ready count, endpoints, bindings, or conditions. Watch rollout and readiness settle instead of assuming the API accepted equals the cluster converged, because controllers reconcile asynchronously and exam snapshots wait for ready state. Check neighbours too: a Service with the wrong selector, a PVC bound to the wrong PV, or a NetworkPolicy selecting the wrong pods all pass apply while failing behaviour. Record the exact kubectl output with timestamps in the ticket, since on a performance exam the controller-visible state is the only evidence that counts, and behaviour after your fix is what the grader simulates. Treat the single node replica pileup as a convergence problem rather than a single command: the API server accepting your manifest is the starting pistol, not the finish line, because controllers, kubelets, and cloud integrations each need their own reconciliation passes before the desired state becomes observable behaviour. Build second-source checks matched to the object type. Deployments converge through ReplicaSet counts and rollout status. Services prove themselves through DNS answers and endpoint slices, never through Service YAML alone. Storage claims prove themselves through Bound status and successful pod mounts in sequence. Nodes prove themselves through conditions returning to Ready with kubelet logs free of the original fault. When two sources disagree, the controller-visible runtime state wins over configuration intentions, and the fix belongs at the source layer feeding the mistaken view. Record command output with timestamps in the ticket, enrol a peer to reproduce your checks without your narration, and only then declare completion. That discipline converts lucky applies into defensible operations, and on a timed performance exam it also stops the most expensive failure mode of all: moving to the next task while the previous one quietly never converged. Under time pressure, run the fastest read-only proof first and the slowest convergence watch second, so partial progress is banked in evidence before the clock forces a decision about where attention earns the most marks.

## How it works in practice

Spread replicas and reserve GPU nodes with affinity and taints.

1. Label nodes by pool and zone topology.
2. Add preferred anti-affinity across hostname to the Deployment.
3. Taint GPU nodes NoSchedule and add tolerations to GPU jobs only.
4. Verify replicas distribute and GPU pods place exclusively.
5. Remove a node from the pool and observe preferred rule behaviour.

```yaml
affinity:
  podAntiAffinity:
    preferredDuringSchedulingIgnoredDuringExecution:
    - weight: 100
      podAffinityTerm:
        labelSelector: {matchLabels: {app: api}}
        topologyKey: kubernetes.io/hostname
tolerations:
- {key: gpu, operator: Equal, value: "true", effect: NoSchedule}
```

Preferred anti-affinity with maximum weight spreads API replicas across hostnames when capacity allows without hard-blocking placement. Tolerations present keys for GPU taints so only annotated GPU jobs schedule on accelerator nodes. Label selectors on both sides must match exactly or rules silently never apply, the classic placement lab failure.

| Mechanism | Strength | Pod effect |
|---|---|---|
| nodeSelector | Hard label equality | Only matching nodes |
| required affinity | Hard rule | Pending if unsatisfiable |
| preferred affinity | Weighted preference | Bends under scarcity |
| taint + toleration | Node repels by default | Tolerating pods only |

## Common pitfalls

- **Required rules everywhere.** Node loss becomes Pending storms. Prefer softness for spread.
- **Selector label mismatches.** Rules match nothing silently. Verify labels on both sides.
- **Tainting without toleration plan.** Workloads strand off pools. Publish toleration guidance.
- **Anti-affinity on single node clusters.** Spread impossible by definition. Match rules to topology.
- **Ignoring FailedScheduling reasons.** Guessing replaces diagnosis. Read aggregated events.

## Exam focus

- Use node selectors and affinity for placement.
- Spread replicas with pod anti-affinity.
- Reserve node pools with taints and tolerations.
- Debug FailedScheduling events to root cause.

## Summary

- The single node replica pileup comes first: read current cluster state before changing anything.
- **Node selectors and affinity choose nodes**: nodeSelector pins pods to nodes carrying exact label values.
- **Pod anti-affinity spreads replicas**: Pod anti-affinity discourages or forbids pods sharing a node or topology domain with matching labelled pods.
- **Taints repel pods lacking tolerations**: Node taints with NoSchedule repel pods unless they carry matching tolerations.
- **Placement debugging reads events and reasons**: Unschedulable pods carry FailedScheduling events itemising affinity, taint, and resource reasons per node.
- Prove controller-visible state with describe output and ready counts, not apply success alone.
