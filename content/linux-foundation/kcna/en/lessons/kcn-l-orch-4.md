---
id: kcn-l-orch-4
exam: kcna
exam_version: Updated KCNA domains and competencies, effective no earlier than 2025-11-24
objective_ids:
- kcn-orch-4
lang: en
title: Persistent volumes and claims
summary: Trace how persistent storage is requested, matched, mounted, and released in Kubernetes.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/storage/persistent-volumes/
  title: Persistent Volumes
  expect:
  - PersistentVolumeClaim
  - StorageClass
  - volume binding
  checked: '2026-12-12'
- url: https://kubernetes.io/docs/concepts/storage/storage-classes/
  title: Storage Classes
  expect:
  - provisioner
  - allowVolumeExpansion
  - volumeBindingMode
  checked: '2026-12-12'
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
A regional health analytics team is moving a report service from a single-node test cluster into a shared Kubernetes cluster. The Pod restarts correctly, but its local files disappear when the replacement lands on another node. The change request asks for durable storage that follows the workload lifecycle without embedding a provider-specific disk name in the application manifest.
:::

## What you need to know

### The storage objects have separate responsibilities

A PersistentVolume (PV) represents storage made available to a cluster. It is a cluster resource with a capacity, access modes, reclaim policy, and a source or provisioner relationship. A PersistentVolumeClaim (PVC) is a namespaced request made by a workload owner. It states the amount and access characteristics needed, and may request a StorageClass. A Pod references the claim by name in its volume declaration. This separation lets a platform team manage storage supply while an application team requests storage without selecting an infrastructure identifier.

A claim is not itself a disk, and a Pod volume declaration does not create durable capacity. The control plane matches a PVC to a suitable PV or asks a StorageClass provisioner to create one. Once bound, the claim-to-volume relationship is exclusive. A Pod mounting the claim receives a filesystem or block device according to the volume source and mode. Kubernetes schedules the Pod with the storage constraints in view, but the actual persistence, replication, snapshots, and failure characteristics depend on the storage implementation.

### Binding and provisioning

Static provisioning means an administrator or external process creates PV objects in advance. A claim can bind to a matching available PV based on storage class, requested capacity, access mode, and any selector. The PV capacity must satisfy the request. A larger PV can satisfy a smaller request, so operators should consider how unmatched capacity is managed. A claim can remain Pending if no compatible volume is available.

Dynamic provisioning uses a StorageClass. The class identifies a provisioner and may carry parameters understood by that provisioner. When a PVC requests the class, the provisioner can create a backing volume and the corresponding PV. The cluster may have a default StorageClass; a PVC that omits `storageClassName` can use that default. An explicit empty string has different meaning: it opts out of default class assignment and is useful when a claim is intended to match a statically created PV without a class. Confirm the cluster's default class before relying on omission.

A StorageClass also controls when binding and provisioning occur. With `Immediate`, provisioning or binding can occur as soon as the claim is created. With `WaitForFirstConsumer`, Kubernetes delays the decision until a Pod uses the claim, allowing topology constraints such as zone and node placement to participate. This avoids creating a zonal disk in a location incompatible with the consumer. It does not guarantee that every scheduler or provisioner combination supports every topology; verify the installed implementation.

### Access modes and volume modes

Access modes describe how a volume can be mounted by nodes. `ReadWriteOnce` permits read-write mounting by a single node at a time. It does not mean only one Pod can use the volume: multiple Pods on the same node may be able to mount it, subject to the volume implementation. `ReadOnlyMany` permits read-only mounts from multiple nodes when supported. `ReadWriteMany` permits read-write mounts from multiple nodes when supported. `ReadWriteOncePod` constrains a volume to read-write use by a single Pod, subject to Kubernetes and CSI driver support.

These modes are matching and mount capabilities, not a distributed locking system. They do not coordinate writes between application replicas or make a database safe for concurrent access. The application still needs appropriate consistency and locking behavior. A requested mode must be supported by both the volume source or driver and the cluster's implementation.

The `volumeMode` is either `Filesystem` or `Block`. Filesystem is the default and exposes a mounted filesystem. Block exposes a raw device to the container through a device path, so the application must understand block storage and format or manage it appropriately. Do not select Block merely because a provider calls its product a disk. Most ordinary application data directories expect a filesystem.

### Expansion and reclamation

A PVC can request more capacity later when the StorageClass and provisioner support expansion. The class can indicate expansion support, but changing a claim does not make every backend expand online or remove filesystem constraints. Follow the storage driver's documented process and inspect the PVC and Pod events after a request. Expansion changes capacity; it is not a backup or a guarantee against data loss.

When a claim is deleted, the PV reclaim policy determines what happens to the backing volume. `Retain` leaves the volume and data for manual recovery or reuse. `Delete` asks the provisioner to remove the backing storage. The policy matters during namespace cleanup and release automation. Check it before deleting production claims. A retained PV often needs deliberate cleanup and sanitization before another workload can use the data.

### Storage is not backup

A persistent volume can outlive a Pod, but it does not automatically provide application-consistent backup, disaster recovery, or cross-zone durability. Those properties belong to the backend and its protection process. A team should define restore objectives, test restores, and understand whether snapshots are crash-consistent or application-consistent. Kubernetes storage objects provide a portable request interface, not a universal storage service with uniform guarantees.

## How it works in practice

The platform team publishes a class named `fast-zonal` backed by its CSI driver. The class uses delayed binding so a consumer's scheduling constraints inform placement. The application team requests a modest filesystem claim and mounts it at the report directory. The following sample illustrates the Kubernetes object relationship; the provisioner name and class parameters must match the installed driver in a real cluster.

```yaml
apiVersion: storage.k8s.io/v1
kind: StorageClass
metadata:
  name: fast-zonal
provisioner: csi.example.invalid/driver
volumeBindingMode: WaitForFirstConsumer
allowVolumeExpansion: true
---
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: report-data
  namespace: analytics
spec:
  accessModes:
    - ReadWriteOnce
  storageClassName: fast-zonal
  resources:
    requests:
      storage: 8Gi
---
apiVersion: v1
kind: Pod
metadata:
  name: report-worker
  namespace: analytics
spec:
  containers:
    - name: worker
      image: example.invalid/report-worker:v2
      volumeMounts:
        - name: data
          mountPath: /var/lib/reports
  volumes:
    - name: data
      persistentVolumeClaim:
        claimName: report-data
```

The `.invalid` endpoints intentionally identify placeholders, not real provisioner or image names. Replace them with values from the cluster's CSI documentation. Apply the class through the platform process and the claim through the application deployment. Then inspect `kubectl get storageclass`, `kubectl get pvc -n analytics`, and `kubectl describe pvc report-data -n analytics`. Before a consuming Pod exists, a delayed-binding claim may remain Pending. After the Pod is created, inspect Pod events and confirm the claim becomes Bound, the Pod schedules, and the expected filesystem is mounted.

If the PVC remains Pending, read its events before changing the request. A message may indicate no matching PV, an unsupported access mode, a missing provisioner, or a topology constraint. If the Pod is Pending, inspect scheduling events and node topology. If the Pod runs but writes fail, inspect filesystem permissions and container identity; a storage claim being Bound proves that a volume was assigned, not that the process can write to the mounted path.

For an expansion change, first verify that the class supports it and that the backend permits the requested size. Edit the PVC request, then observe claim conditions, events, and filesystem capacity from the workload. Keep a backup and a rollback plan. Do not delete and recreate a claim just to force a size change, because deletion can trigger reclaim behavior and data loss.

## Comparison

| Choice | What it controls | Useful when | Main check |
|---|---|---|---|
| Static PV | Pre-created cluster storage supply | Capacity is managed manually or specially | Does a claim match class, size, mode, and selector? |
| Dynamic StorageClass | Provisioning policy for claims | Teams need self-service within platform rules | Is the provisioner installed and correctly configured? |
| Immediate binding | Bind or provision at claim creation | Placement is not consumer-dependent | Can the selected volume reach the eventual node? |
| WaitForFirstConsumer | Delayed binding tied to scheduling | Storage has topology constraints | Does the provisioner support the scheduler's topology? |
| Filesystem mode | Mounted directory tree | Applications read and write files | Are mount path and process permissions correct? |
| Block mode | Raw device access | Software manages a block device directly | Does the application initialize and use the device safely? |

:::warning Common pitfalls
- **Treating a PVC as the storage itself.** Inspect the bound PV and provider behavior to understand the actual durability and failure domain.
- **Assuming `ReadWriteOnce` means one Pod.** It describes node-level mounting, and same-node Pods may share it. Use the correct mode and application coordination.
- **Assuming an omitted class means no class.** A default StorageClass can be assigned. Specify the intended class or explicitly opt out when static matching is required.
- **Reading Pending as a generic capacity error.** Events often reveal a class, mode, provisioner, or topology mismatch. Use those details before editing the manifest.
- **Deleting a claim to fix a provisioning problem.** The reclaim policy may delete backing data. Check policy and recovery requirements first.
- **Equating persistent storage with backup.** Test restores and document backend and application consistency guarantees separately.
:::

:::exam-lens Exam focus
- Distinguish PV supply, PVC request, StorageClass policy, and Pod consumption.
- Predict whether static binding or dynamic provisioning is involved from the claim and class.
- Recognize why `WaitForFirstConsumer` can solve topology-aware placement issues.
- Interpret access modes and filesystem versus block volume modes accurately.
- Identify reclaim policy and expansion support as lifecycle concerns.
:::

```oca-lab
{
  "id": "kcna-orch-4-delayed-binding-claim",
  "type": "branch",
  "title": "Resolve a delayed volume binding",
  "start": "consumer",
  "nodes": {
    "consumer": {
      "prompt": "PVC `archive-data` is Pending, uses a class with `WaitForFirstConsumer`, and has no Pod reference. Events show no error. What is the next useful check?",
      "choices": [
        {
          "label": "Delete the claim and create it again with the same class",
          "verdict": "avoid",
          "outcome": "The recreated claim has the same delayed-binding condition and may introduce reclaim risk.",
          "explain": "No event points to a failed provisioner, and recreation does not supply a consumer."
        },
        {
          "label": "Inspect the workload manifest and schedule the intended consumer through the normal change process",
          "verdict": "best",
          "next": "placement",
          "outcome": "The scheduler can evaluate consumer placement before the claim binds.",
          "explain": "The class intentionally delays binding until a consumer provides scheduling context."
        }
      ]
    },
    "placement": {
      "prompt": "After the consumer Pod is created, it remains Pending. PVC events now report that no suitable node satisfies the volume topology. What evidence should guide the next action?",
      "choices": [
        {
          "label": "Compare node scheduling constraints with the StorageClass and provisioner topology events",
          "verdict": "best",
          "outcome": "The team can determine whether workload constraints or available storage topology prevent placement.",
          "explain": "The new event identifies a topology and scheduling mismatch after consumer creation."
        },
        {
          "label": "Increase the requested capacity because the Pod has not scheduled",
          "verdict": "avoid",
          "outcome": "A larger request may further restrict matching volumes without resolving node topology.",
          "explain": "The observed failure names node suitability, not insufficient capacity."
        }
      ]
    }
  }
}
```

:::predict A claim remains Pending after a deployment change. Its StorageClass uses `WaitForFirstConsumer`, no Pod references the claim yet, and events show no provisioning error. A teammate proposes deleting and recreating the claim because Pending is treated as a storage failure. What should the operator verify before taking a destructive lifecycle action?
Confirm whether a consumer Pod has been scheduled and review the claim events and class binding mode. With `WaitForFirstConsumer`, waiting for a consumer is expected. The available evidence does not show a provisioner failure, and deleting the claim could invoke reclaim behavior without addressing the missing consumer.
:::

## Summary

- PVs represent cluster storage supply, while PVCs are namespaced requests.
- StorageClasses connect claims to dynamic provisioners and can control binding behavior.
- Delayed binding lets scheduling topology inform volume placement.
- Access modes describe mounting capability and do not replace application-level coordination.
- Reclaim policy determines the storage action after claim release.
- Persistent storage does not replace backup, restore testing, or backend guarantees.
