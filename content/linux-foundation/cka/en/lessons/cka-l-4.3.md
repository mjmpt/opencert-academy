---
id: cka-l-4.3
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-4.3]
lang: en
title: "Managing PersistentVolumes and PersistentVolumeClaims"
summary: "Bind claims to volumes, troubleshoot binding failures, and manage the PV lifecycle safely."
origin: ai-draft
sources:
  - url: https://kubernetes.io/docs/concepts/storage/persistent-volumes/
    title: "Persistent Volumes (Kubernetes)"
    checked: 2026-12-11
    expect: ["PersistentVolume"]
  - url: https://kubernetes.io/docs/concepts/storage/storage-classes/
    title: "Storage Classes (Kubernetes)"
    checked: 2026-12-11
    expect: ["StorageClass provides a way for administrators to describe the classes of storage they offer"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A claim sits Pending while an apparently perfect PV sits Available. Labels match, sizes look right, yet binding refuses. The storage class on the claim is blank while the PV belongs to gold, and the binder requires equality when both specify classes. PV and PVC lifecycle management is the practical storage competency tying classes, modes, and policies together.

## What you need to know

### PVs are cluster resources, PVCs are requests

A PersistentVolume is a cluster scoped piece of storage with capacity, access modes, reclaim policy, storage class, and volume source. A PersistentVolumeClaim in a namespace requests resources: amount, modes, selector, and class. The binder matches claims to suitable PVs or triggers dynamic provisioning. Claim status moves Pending to Bound. Volume status moves Available to Bound, then Released or Failed after claim deletion per reclaim policy. The administrator reads both objects together because binding is a two-sided contract.

Binding is a contract between two objects. Read both sides.

### Matching rules decide binding

A claim binds a PV when capacity suffices, access modes intersect, storage class matches including blank nuances, and selector labels match. Smallest sufficient PV wins among candidates. Dynamic provisioning bypasses matching by creating exact volumes from class templates. The scenario Pending claim had blank class against gold PV after adopting default class confusion. Explicit class alignment fixes it. Exam tasks engineer binding failures from single field mismatches: size, mode, class, or selector.

One field mismatch blocks binding indefinitely. Compare field by field.

### Lifecycle states tell operational stories

Released PVs retain data and old claim references until reclaim handling clears them, blocking reuse until edited or recreated. Retain policies require manual pvReclaim handling with data owners. Failed PVs indicate provisioning or attach errors needing driver attention. Deleting Bound PVs directly is refused while claims live. The administrator processes Released database volumes through data verification before recycling capacity. Lifecycle literacy prevents both data loss through hasty deletion and capacity leaks through forgotten releases.

Released means waiting for human data decisions. Automate witnessing, not deleting.

### Troubleshooting starts with events and pair views

kubectl describe pvc shows binder events and conditions. Listing pv and pvc side by side reveals mismatches visually. StorageClass inspection verifies provisioner health. Pod mount failures after binding shift diagnosis to CSI node plugins and node attach limits. The scenario descends this ladder: binder mismatch first, provisioning second, attach third. Storage exam tasks grade outcomes through claim Bound status and pod mounts succeeding, rewarding layered diagnosis.

Binder events first, provisioner second, attach third. Layer order saves hours.

Verification means reading cluster state back through a second command rather than remembering the apply you issued. For the almost matching volume, describe the object with kubectl get and kubectl describe, then check the fields that grade the task: image, replicas, ready count, endpoints, bindings, or conditions. Watch rollout and readiness settle instead of assuming the API accepted equals the cluster converged, because controllers reconcile asynchronously and exam snapshots wait for ready state. Check neighbours too: a Service with the wrong selector, a PVC bound to the wrong PV, or a NetworkPolicy selecting the wrong pods all pass apply while failing behaviour. Record the exact kubectl output with timestamps in the ticket, since on a performance exam the controller-visible state is the only evidence that counts, and behaviour after your fix is what the grader simulates. Treat the almost matching volume as a convergence problem rather than a single command: the API server accepting your manifest is the starting pistol, not the finish line, because controllers, kubelets, and cloud integrations each need their own reconciliation passes before the desired state becomes observable behaviour. Build second-source checks matched to the object type. Deployments converge through ReplicaSet counts and rollout status. Services prove themselves through DNS answers and endpoint slices, never through Service YAML alone. Storage claims prove themselves through Bound status and successful pod mounts in sequence. Nodes prove themselves through conditions returning to Ready with kubelet logs free of the original fault. When two sources disagree, the controller-visible runtime state wins over configuration intentions, and the fix belongs at the source layer feeding the mistaken view. Record command output with timestamps in the ticket, enrol a peer to reproduce your checks without your narration, and only then declare completion. That discipline converts lucky applies into defensible operations, and on a timed performance exam it also stops the most expensive failure mode of all: moving to the next task while the previous one quietly never converged. Under time pressure, run the fastest read-only proof first and the slowest convergence watch second, so partial progress is banked in evidence before the clock forces a decision about where attention earns the most marks.

## How it works in practice

Bind a pending claim by aligning class, mode, size, and selector.

1. List PVs and PVCs and identify the Pending pairing failure.
2. Compare class, modes, capacity, and selector fields side by side.
3. Correct the claim class and confirm Bound status.
4. Mount the bound volume in a pod and verify writes persist across pod recreation.
5. Test Released handling with Retain policy in staging.

```bash
kubectl get pv,pvc -n database
kubectl describe pvc db-data -n database
kubectl get sc
kubectl describe pod db-0 -n database | grep -A5 Volume
```

Paired listing exposes the class mismatch visually. PVC describe events confirm binder reasoning before correction. StorageClass listing verifies the intended class exists with correct provisioner. Pod volume describe after binding confirms mount source, completing the path from claim request to container file.

| State pair | Meaning | Action |
|---|---|---|
| PVC Pending, PV Available | Matching failure | Compare fields |
| PVC Bound, pod pending | Mount or attach fault | CSI node and events |
| PV Released | Claim deleted, Retain holding | Data decision before reuse |
| PVC Pending, no PV | Provisioner path | Class and driver events |

## Common pitfalls

- **Guessing label fixes for class mismatches.** Binding compares every field. Diff systematically.
- **Deleting Bound PVs directly.** Claims block deletion. Remove claims first.
- **Recycling Released volumes blindly.** Data ownership unresolved. Verify contents first.
- **Static PVs for every claim.** Dynamic provisioning exists. Reserve static for special hardware.
- **Ignoring attach errors post-bind.** Binding success is not mount success. Verify pod writes.

## Exam focus

- Match claims to volumes by class, mode, size, and labels.
- Drive dynamic provisioning through StorageClasses.
- Handle Released and Failed PV lifecycle states.
- Debug binding failures from binder events.

## Summary

- The almost matching volume comes first: read current cluster state before changing anything.
- **PVs are cluster resources, PVCs are requests**: A PersistentVolume is a cluster scoped piece of storage with capacity, access modes, reclaim policy, storage class, and volume source.
- **Matching rules decide binding**: A claim binds a PV when capacity suffices, access modes intersect, storage class matches including blank nuances, and selector labels match.
- **Lifecycle states tell operational stories**: Released PVs retain data and old claim references until reclaim handling clears them, blocking reuse until edited or recreated.
- **Troubleshooting starts with events and pair views**: kubectl describe pvc shows binder events and conditions.
- Prove controller-visible state with describe output and ready counts, not apply success alone.
