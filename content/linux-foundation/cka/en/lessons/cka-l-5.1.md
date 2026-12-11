---
id: cka-l-5.1
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-5.1]
lang: en
title: "Troubleshooting clusters and nodes: conditions and events"
summary: "Diagnose node NotReady conditions, kubelet failures, and cluster health from describe output and events."
origin: ai-draft
sources:
  - url: https://kubernetes.io/docs/tasks/debug/debug-cluster/
    title: "Debugging Clusters (Kubernetes)"
    checked: 2026-12-11
    expect: ["Debugging"]
  - url: https://kubernetes.io/docs/concepts/cluster-administration/networking/
    title: "Cluster Networking (Kubernetes)"
    checked: 2026-12-11
    expect: ["networking"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

Several pods pend while one node flips NotReady intermittently. The node showsroutes and kubelet restarts chase each other. The administrator reads node conditions, kubelet journal errors, and cluster events before touching workloads. Cluster and node troubleshooting carries the heaviest CKA domain weight at thirty percent combined with related tasks.

## What you need to know

### Node conditions narrate node health

kubectl describe node reports conditions including Ready, MemoryPressure, DiskPressure, PIDPressure, and NetworkUnavailable with reasons, messages, and last transitions. Ready Unknown or False with kubelet stopped heartbeats points at node or kubelet failure. DiskPressure explains image garbage collection pressure and pod evictions. The scenario node shows NetworkUnavailable True tying pod network failures to CNI on that node specifically. Conditions are structured health statements, superior to guessing from workload symptoms.

Conditions with reasons localise node faults faster than pod symptoms.

### Kubelet is the node agent to inspect

kubelet runs on every node managing pods, probes, image pulls, and status reporting to the API. journalctl -u kubelet exposes runtime, CNI, and probe failures. kubelet configuration and certificates affect API connectivity. Node NotReady after kubelet failure recovers when kubelet restarts reporting Ready. The administrator reads kubelet logs on the affected node before restarting anything. Exam environments simulate node faults in seeded clusters, expecting condition reading and log discipline.

Kubelet logs name CNI, runtime, and probe faults per node.

### Events record cluster behaviour chronologically

Events capture scheduling decisions, failed pulls, probe failures, and binding outcomes with timestamps across objects. Cluster scoped event listing during incidents orders cause and effect. The scenario events show network plugin errors preceding pod failures, ordering the investigation correctly. Event retention is limited, so incidents reward prompt reading. kubectl get events --sort-by=.metadata.creationTimestamp is the incident timeline command. Component health synthesis draws on events plus conditions plus logs together.

Event timelines order causes before effects. Read them early in incidents.

### Cordoning contains node faults safely

When nodes misbehave, cordon stops new placements while diagnosis proceeds, and drain moves workloads if evacuation is decided. Node remediation decisions balance workload disruption against fault spread. The scenario cordons the flapping node while CNI repairs proceed, preventing new pods landing into broken networking. CKA troubleshooting tasks grade containment actions alongside diagnosis. Node lifecycle operations from installation lessons become incident tools here.

Cordon first when nodes misbehave. Diagnosis continues without new victims.

Verification means reading cluster state back through a second command rather than remembering the apply you issued. For the flapping NotReady node, describe the object with kubectl get and kubectl describe, then check the fields that grade the task: image, replicas, ready count, endpoints, bindings, or conditions. Watch rollout and readiness settle instead of assuming the API accepted equals the cluster converged, because controllers reconcile asynchronously and exam snapshots wait for ready state. Check neighbours too: a Service with the wrong selector, a PVC bound to the wrong PV, or a NetworkPolicy selecting the wrong pods all pass apply while failing behaviour. Record the exact kubectl output with timestamps in the ticket, since on a performance exam the controller-visible state is the only evidence that counts, and behaviour after your fix is what the grader simulates. Treat the flapping NotReady node as a convergence problem rather than a single command: the API server accepting your manifest is the starting pistol, not the finish line, because controllers, kubelets, and cloud integrations each need their own reconciliation passes before the desired state becomes observable behaviour. Build second-source checks matched to the object type. Deployments converge through ReplicaSet counts and rollout status. Services prove themselves through DNS answers and endpoint slices, never through Service YAML alone. Storage claims prove themselves through Bound status and successful pod mounts in sequence. Nodes prove themselves through conditions returning to Ready with kubelet logs free of the original fault. When two sources disagree, the controller-visible runtime state wins over configuration intentions, and the fix belongs at the source layer feeding the mistaken view. Record command output with timestamps in the ticket, enrol a peer to reproduce your checks without your narration, and only then declare completion. That discipline converts lucky applies into defensible operations, and on a timed performance exam it also stops the most expensive failure mode of all: moving to the next task while the previous one quietly never converged. Under time pressure, run the fastest read-only proof first and the slowest convergence watch second, so partial progress is banked in evidence before the clock forces a decision about where attention earns the most marks.

## How it works in practice

Diagnose a NotReady node from conditions, kubelet logs, and events.

1. Read node conditions and identify the failing reason.
2. Inspect kubelet journal on the node for CNI or runtime errors.
3. Build an event timeline around the fault window.
4. Cordon the node to stop new placements during repair.
5. Restore the fault cause and verify Ready condition returns.

```bash
kubectl describe node node3 | grep -A12 Conditions
kubectl get events -A --sort-by=.metadata.creationTimestamp | tail -30
ssh node3 journalctl -u kubelet -n 80 --no-pager
kubectl cordon node3
kubectl get nodes
```

Node conditions name the fault category before any host access. Event timeline orders plugin failures against pod symptoms, proving sequence. Kubelet journal on the node supplies the mechanism behind the condition. Cordoning protects pending workloads while repair proceeds, and nodes listing verifies containment and eventual recovery states.

| Signal | Source | Points at |
|---|---|---|
| Condition reasons | describe node | Pressure or network faults |
| Kubelet journal | Node host logs | Runtime, CNI, probe errors |
| Events timeline | API objects | Scheduling and pull failures |
| Pod symptoms | Workload status | Effect, not cause |

## Common pitfalls

- **Restarting pods for node faults.** Leaves causes untouched. Read conditions first.
- **Ignoring pressure conditions.** DiskPressure evicts with reasons logged. Free disk deliberately.
- **Late event reading.** Retention expires evidence. Timeline early.
- **Uncordoning without cause fixed.** New pods hit broken nodes. Verify condition recovery.
- **Host guessing remotely.** Kubelet logs localise mechanism. Read node journals.

## Exam focus

- Read node conditions and pressure signals.
- Interpret kubelet logs for node-local faults.
- Build event timelines during incidents.
- Contain faulty nodes with cordon and drain decisions.

## Summary

- The flapping notready node comes first: read current cluster state before changing anything.
- **Node conditions narrate node health**: kubectl describe node reports conditions including Ready, MemoryPressure, DiskPressure, PIDPressure, and NetworkUnavailable with reasons, messages, and last transitions.
- **Kubelet is the node agent to inspect**: kubelet runs on every node managing pods, probes, image pulls, and status reporting to the API.
- **Events record cluster behaviour chronologically**: Events capture scheduling decisions, failed pulls, probe failures, and binding outcomes with timestamps across objects.
- **Cordoning contains node faults safely**: When nodes misbehave, cordon stops new placements while diagnosis proceeds, and drain moves workloads if evacuation is decided.
- Prove controller-visible state with describe output and ready counts, not apply success alone.
