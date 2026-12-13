---
id: cka-l-4.2
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-4.2]
lang: en
title: "Volume types, access modes, and reclaim policies"
summary: "Configure volume types correctly with access modes, reclaim policies, and data safety consequences."
origin: ai-draft
sources:
  - url: https://kubernetes.io/docs/concepts/storage/persistent-volumes/
    title: "Persistent Volumes (Kubernetes)"
    checked: 2026-12-13
    expect: ["ReadWriteOncePod", "single node"]
  - url: https://kubernetes.io/docs/concepts/storage/storage-classes/
    title: "Storage Classes (Kubernetes)"
    checked: 2026-12-13
    expect: ["StorageClass provides a way for administrators to describe the classes of storage they offer"]
  - url: https://kubernetes.io/docs/concepts/storage/volumes/
    title: "Volumes (Kubernetes)"
    checked: 2026-12-13
    expect: ["ephemeral volumes", "secret"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A database claim needs a single-node read-write mount, while a shared cache needs multi-node reads and writes. The administrator checks the CSI driver capabilities, access modes, and reclaim policy before deploying either workload. Volume type, access mode, and reclaim policy must agree or storage fails at bind or mount time. These three attributes are explicit CKA storage objectives with hard failure semantics.

## What you need to know

### Volume sources differ fundamentally

PersistentVolumes can use CSI storage or NFS shares. Pod volumes such as ConfigMap and Secret projections supply configuration without a persistent claim. Block volumes suit databases with single writer attach semantics. Some network file systems support multi-node access, while other drivers expose different capabilities. Check the CSI driver and storage backend documentation before relying on shared access. The scenario database needs a CSI block volume while shared caches need file storage. Source type mismatch persists through every later layer: no access mode fixes block storage asked to behave like a shared filesystem.

Check the storage driver capabilities. Backend labels alone do not prove an access mode is supported.

### Access modes declare sharing capability

ReadWriteOnce allows read-write mounting from one node at a time. Multiple pods on that same node may use the volume, depending on the driver and workload. ReadWriteOncePod restricts the volume to a single pod cluster-wide on supported CSI volumes. ReadOnlyMany allows many readers. ReadWriteMany allows read-write mounts from multiple nodes only when the storage driver supports that capability. Do not infer this from a block or file label alone. Modes are capabilities asserted by PV and requested by PVC; binding requires compatibility. A claim requesting ReadWriteMany cannot bind to a volume that does not advertise a compatible mode. Honest mode declarations prevent scheduling and mount failures downstream.

Access modes must match driver capabilities and workload sharing needs.

### Reclaim policies decide data fate

When a PVC is deleted, the bound PV follows reclaimPolicy: Delete removes cloud volume data with the claim, Retain keeps the volume and data for manual handling marking it Released, Recycle is a legacy NFS clearing behaviour largely obsolete. Delete suits ephemeral workloads and cost hygiene. Retain suits databases needing forensic recovery windows. The scenario database class uses Retain after an accidental claim deletion nearly destroyed the only copy. Reclaim policy is data safety policy encoded in storage classes.

Retain protects databases. Delete protects wallets. Choose consciously.

### Volume types for ephemeral needs differ again

emptyDir gives pod lifetime scratch shared between containers in a pod. configMap and secret volumes project small data. downwardAPI exposes pod metadata. These ephemeral types need no PVs and vanish with pods. Choosing ephemeral storage for persistent data causes loss at pod recreation, an architectural error exam scenarios plant. The administrator audits workloads using emptyDir for caches that must survive restarts and migrates them to PVCs. Type literacy spans persistent and ephemeral volume families.

Ephemeral volumes die with pods. Persistent data belongs on PVCs.

Verification means reading cluster state back through a second command rather than remembering the apply you issued. For the unbindable shared cache, describe the object with kubectl get and kubectl describe, then check the fields that grade the task: image, replicas, ready count, endpoints, bindings, or conditions. Watch rollout and readiness settle instead of assuming the API accepted equals the cluster converged, because controllers reconcile asynchronously and exam snapshots wait for ready state. Check neighbours too: a Service with the wrong selector, a PVC bound to the wrong PV, or a NetworkPolicy selecting the wrong pods all pass apply while failing behaviour. Record the exact kubectl output with timestamps in the ticket, since on a performance exam the controller-visible state is the only evidence that counts, and behaviour after your fix is what the grader simulates. Treat the unbindable shared cache as a convergence problem rather than a single command: the API server accepting your manifest is the starting pistol, not the finish line, because controllers, kubelets, and cloud integrations each need their own reconciliation passes before the desired state becomes observable behaviour. Build second-source checks matched to the object type. Deployments converge through ReplicaSet counts and rollout status. Services prove themselves through DNS answers and endpoint slices, never through Service YAML alone. Storage claims prove themselves through Bound status and successful pod mounts in sequence. Nodes prove themselves through conditions returning to Ready with kubelet logs free of the original fault. When two sources disagree, the controller-visible runtime state wins over configuration intentions, and the fix belongs at the source layer feeding the mistaken view. Record command output with timestamps in the ticket, enrol a peer to reproduce your checks without your narration, and only then declare completion. That discipline converts lucky applies into defensible operations, and on a timed performance exam it also stops the most expensive failure mode of all: moving to the next task while the previous one quietly never converged. Under time pressure, run the fastest read-only proof first and the slowest convergence watch second, so partial progress is banked in evidence before the clock forces a decision about where attention earns the most marks.

## How it works in practice

Match a database and a shared cache to correct volume types and modes.

1. Identify block versus file backend for database and cache workloads.
2. Request ReadWriteOnce in the database PVC when one-node attachment is appropriate.
3. Declare ReadWriteMany only when the storage driver supports multi-node read-write mounts.
4. Set Retain reclaim on database class, Delete on ephemeral classes.
5. Verify claims bind with compatible modes and test reclaim behaviour in staging.

```bash
kubectl get pv,pvc -A
kubectl describe pv pv-db-01 | grep -E "Access Modes|Reclaim|StorageClass"
kubectl get sc fast-ssd bulk-nfs -o yaml | grep -E "name:|reclaimPolicy|provisioner"
```

PV describe output shows access modes and reclaim policy governing binding and fate. StorageClass listing confirms reclaim policy inherited by dynamically provisioned volumes belongs to the class. PVC status in the full listing proves mode compatibility at bind time before pods ever mount.

| Mode | Meaning | Backend fit |
|---|---|---|
| ReadWriteOnce | Read-write mount from one node, possibly several pods on that node | Common for single-node block volumes |
| ReadOnlyMany | Many readers | Shared read datasets |
| ReadWriteMany | Read-write mounts from multiple nodes | Drivers that explicitly support this mode |
| ReadWriteOncePod | One pod cluster-wide, when supported | Strict single-pod volumes |

## Common pitfalls

- **ReadWriteMany without backend support.** The claim may not bind or mount. Confirm driver capabilities first.
- **Delete reclaim on irreplaceable data.** Accidental claim deletion destroys copies. Retain databases.
- **emptyDir for must-survive data.** Pod death loses data. Use PVCs for persistence.
- **Ignoring class reclaim inheritance.** Dynamic PVs inherit fate from class. Audit classes.
- **Access mode wishful thinking.** Binding requires capability match. Declare honestly.

## Exam focus

- Select volume sources by workload requirements.
- Declare compatible access modes per backend.
- Set reclaim policies as data safety decisions.
- Distinguish ephemeral volume types from PVC backed storage.

## Summary

- The unbindable shared cache comes first: read current cluster state before changing anything.
- **Volume sources differ fundamentally**: PersistentVolumes can use CSI storage or NFS shares. Pod volumes such as ConfigMap and Secret projections supply configuration without a persistent claim.
- **Access modes declare sharing capability**: ReadWriteOnce allows read-write mounting from one node at a time. Multiple pods on that same node may use the volume, depending on the driver and workload. ReadWriteOncePod restricts the volume to a single pod cluster-wide on supported CSI volumes.
- **Reclaim policies decide data fate**: When a PVC is deleted, the bound PV follows reclaimPolicy: Delete removes cloud volume data with the claim, Retain keeps the volume and data for manual handling marking it Released, Recycle is a legacy NFS clearing behaviour largely obsolete.
- **Volume types for ephemeral needs differ again**: emptyDir gives pod lifetime scratch shared between containers in a pod.
- Prove controller-visible state with describe output and ready counts, not apply success alone.
