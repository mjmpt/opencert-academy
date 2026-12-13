---
id: cka-l-5.1b
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-5.1]
lang: en
title: "Node incidents in practice: pressure, eviction, and recovery"
summary: "Handle memory and disk pressure evictions, recover nodes, and verify workloads reschedule correctly."
origin: ai-draft
sources:
  - url: https://kubernetes.io/docs/concepts/scheduling-eviction/node-pressure-eviction/
    title: "Node-pressure Eviction (Kubernetes)"
    checked: 2026-12-13
    expect: ["node-pressure eviction", "Pod Priority"]
  - url: https://kubernetes.io/docs/concepts/cluster-administration/logging/
    title: "Logging Architecture (Kubernetes)"
    checked: 2026-12-13
    expect: ["Log rotation"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A node under disk pressure evicts pods mid-incident while memory pressure threatens the API tier. Logs fill disks with preventable rotation failures. The administrator frees image cache, fixes log rotation, checks memory requests and pod priority, and watches workloads reschedule to healthy nodes. Node recovery operations complete the troubleshooting pair with cluster conditions.

## What you need to know

### Pressure conditions trigger kubelet eviction

Under memory pressure, kubelet ranks eligible pods by whether usage exceeds requests, pod Priority, and usage relative to requests. QoS classes provide a useful clue, but BestEffort is not guaranteed to be evicted before every Burstable pod in all cases. DiskPressure can indicate low space or too few free inodes. For disk space, check which filesystem crossed its threshold. The storage counted against each pod depends on the filesystem layout. For inode or PID starvation, relative pod priority determines the order. Review the node-pressure eviction documentation before inferring the victim order from QoS alone. The scenario disk pressure came from unrotated container logs and stale images consuming nodefs. Reading eviction events in pod status explains missing pods better than controller suspicion.

Identify the scarce resource before you predict the eviction order. Pod status records eviction reasons.

### Recovery frees real resources, not hopes

Disk recovery clears unused images with crictl or runtime tools, rotates or caps logs, and removes orphaned data after ownership checks. Memory recovery requires workload rightsizing or node capacity changes. Kubelet garbage collection thresholds for images and containers run automatically but cannot fix unbounded log growth. The administrator fixes log rotation configuration that allowed unbounded growth, then clears cache. Conditions clear when thresholds pass, proving recovery mechanically.

Free the resource that pressured the node. Conditions clear as proof.

### Rescheduling must land within disruption budgets

Evicted managed pods recreate on other nodes through controllers, respecting PodDisruptionBudgets during voluntary moves but not under forced evictions where availability already suffered. Capacity on surviving nodes decides placement speed. Cordon during recovery prevents refilling the sick node. The scenario watches API replicas reconverge on healthy nodes within PDB limits after disk recovery. Verification combines node conditions Ready with deployment availability targets met.

Controllers reschedule evicted pods. Budgets bound voluntary disruption, not faults.

### Post-incident hardening prevents recurrence

Log rotation limits per container, image garbage collection thresholds, node alerts on pressure conditions, and request sizing from usage all emerge from the incident. The administrator files hardening changes with the same rigour as the fix. CKA scenarios grade immediate recovery, but professional practice records preventive actions. Node incident reviews convert one noisy node into fleet wide resilience improvements. Troubleshooting competency includes closing the loop organisationally.

Incidents end with hardening tickets, not just green dashboards.

Verification means reading cluster state back through a second command rather than remembering the apply you issued. For the disk pressure eviction storm, describe the object with kubectl get and kubectl describe, then check the fields that grade the task: image, replicas, ready count, endpoints, bindings, or conditions. Watch rollout and readiness settle instead of assuming the API accepted equals the cluster converged, because controllers reconcile asynchronously and exam snapshots wait for ready state. Check neighbours too: a Service with the wrong selector, a PVC bound to the wrong PV, or a NetworkPolicy selecting the wrong pods all pass apply while failing behaviour. Record the exact kubectl output with timestamps in the ticket, since on a performance exam the controller-visible state is the only evidence that counts, and behaviour after your fix is what the grader simulates. Treat the disk pressure eviction storm as a convergence problem rather than a single command: the API server accepting your manifest is the starting pistol, not the finish line, because controllers, kubelets, and cloud integrations each need their own reconciliation passes before the desired state becomes observable behaviour. Build second-source checks matched to the object type. Deployments converge through ReplicaSet counts and rollout status. Services prove themselves through DNS answers and endpoint slices, never through Service YAML alone. Storage claims prove themselves through Bound status and successful pod mounts in sequence. Nodes prove themselves through conditions returning to Ready with kubelet logs free of the original fault. When two sources disagree, the controller-visible runtime state wins over configuration intentions, and the fix belongs at the source layer feeding the mistaken view. Record command output with timestamps in the ticket, enrol a peer to reproduce your checks without your narration, and only then declare completion. That discipline converts lucky applies into defensible operations, and on a timed performance exam it also stops the most expensive failure mode of all: moving to the next task while the previous one quietly never converged. Under time pressure, run the fastest read-only proof first and the slowest convergence watch second, so partial progress is banked in evidence before the clock forces a decision about where attention earns the most marks.

## How it works in practice

Recover a disk-pressured node and verify workload reconvergence.

1. Identify pressure condition and evicted pods with reasons.
2. Free image cache and fix unbounded log growth on the node.
3. Watch pressure conditions clear in describe node output.
4. Verify evicted workloads rescheduled within availability targets.
5. File hardening actions for rotation, thresholds, and alerts.

```bash
kubectl describe node node3 | grep -A10 Conditions
kubectl get pods -A --field-selector=status.phase=Failed
ssh node3 df -h && ssh node3 crictl images | head
kubectl get nodes -w
```

Conditions confirm disk pressure as the eviction trigger. Failed pod inspection shows eviction reasons recorded by kubelet. Node disk and image listing quantify the local resource fault. Watching nodes during recovery proves condition clearance, while deployment status in the full workflow confirms replica reconvergence elsewhere.

| Pressure | Victim order | Recovery lever |
|---|---|---|
| MemoryPressure | Request overage, Priority, and usage relative to requests | Rightsize workloads or add capacity |
| DiskPressure | Low free space or inodes on a monitored filesystem | Images, logs, orphan data |
| PIDPressure | Few available process IDs | Leaking workloads identified |

## Common pitfalls

- **Restarting evicted pods onto sick node.** Pressure evicts again. Cordon until recovered.
- **Deleting logs without rotation fix.** Growth recurs within hours. Cap generation sources.
- **Blaming controllers for evictions.** Kubelet acted on conditions. Read pod status reasons.
- **Ignoring QoS in victim surprises.** QoS is only one clue to ranking. Check request values, Priority, and usage.
- **Closing incidents without hardening.** Preventable pressure returns. File preventive actions.

## Exam focus

- Interpret pressure conditions and eviction reasons.
- Free node resources at their real sources.
- Verify workload rescheduling and availability recovery.
- Harden nodes against recurrence after incidents.

## Summary

- The disk pressure eviction storm comes first: read current cluster state before changing anything.
- **Pressure conditions trigger kubelet eviction**: Under memory pressure, kubelet ranks eligible pods by whether usage exceeds requests, pod Priority, and usage relative to requests. QoS classes provide a useful clue, but BestEffort is not guaranteed to be evicted before every Burstable pod in all cases.
- **Recovery frees real resources, not hopes**: Disk recovery clears unused images with crictl or runtime tools, rotates or caps logs, and removes orphaned data after ownership checks.
- **Rescheduling must land within disruption budgets**: Evicted managed pods recreate on other nodes through controllers, respecting PodDisruptionBudgets during voluntary moves but not under forced evictions where availability already suffered.
- **Post-incident hardening prevents recurrence**: Log rotation limits per container, image garbage collection thresholds, node alerts on pressure conditions, and request sizing from usage all emerge from the incident.
- Prove controller-visible state with describe output and ready counts, not apply success alone.
