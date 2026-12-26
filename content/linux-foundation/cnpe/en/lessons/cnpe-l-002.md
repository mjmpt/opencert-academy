---
id: cnpe-l-002
exam: cnpe
exam_version: Current CNCF CNPE curriculum, unversioned
objective_ids:
- cnpe-1.1
lang: en
title: Match persistent storage to workload lifecycle
summary: Follow a claim from request to volume and choose storage behavior that fits topology, access, and data-retention
  requirements.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/storage/persistent-volumes/
  title: Persistent Volumes
  checked: '2026-12-13'
  expect:
  - Persistent Volumes
- url: https://kubernetes.io/docs/concepts/storage/storage-classes/
  title: Storage Classes, Kubernetes
  checked: '2026-12-13'
  expect:
  - StorageClass provides a way for administrators to describe the classes of storage they offer
  - WaitForFirstConsumer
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
A media company is moving a stateful rendering queue onto a Kubernetes cluster spanning two zones. A claim stays Pending in one environment, while another environment deletes its cloud disk after a test namespace is removed. The platform engineer must explain the binding delay and make retention behavior explicit before migrating production workloads.
:::

## What you need to know

### The request and the resource

A PersistentVolume (PV) represents storage available to the cluster. It may be created by an administrator or provisioned dynamically by a storage driver. A PersistentVolumeClaim (PVC) is a namespaced request for capacity and capabilities. A Pod references the claim, not a cloud disk identifier. This separation lets application teams request storage using a stable API while platform operators control which storage classes and drivers are offered.

A StorageClass describes a class of provisioned storage. It can name a provisioner, parameters, a reclaim policy, and a volume binding mode. A PVC can select a class explicitly. If a default class is configured, a claim without a class may use it. A platform should make its default clear, because a workload that omits `storageClassName` can receive a different performance, cost, or retention profile after the default changes.

Provisioning is not the same as backup. A PV and its claim define how a Pod obtains a volume. They do not prove that the data has a recoverable backup, that replication meets a recovery objective, or that a restore has been tested. Workload owners must define data durability and recovery requirements alongside the storage request. A snapshot is useful only when its lifecycle, access, and restore path are understood.

### Binding, access, and topology

With immediate binding, a PVC may bind or provision a volume as soon as the claim exists. This works when storage is available from all eligible nodes. A topology-constrained disk can be provisioned in a zone before the scheduler knows where the Pod can run. The volume and Pod can then be incompatible. `WaitForFirstConsumer` delays binding until a Pod using the claim is created, allowing the scheduler's placement constraints to inform provisioning. The storage driver must support this mode.

Access modes describe how a volume may be mounted according to the provider and driver. They are not a general file-locking or authorization system. For example, `ReadWriteOnce` means read-write mounting by one node, not necessarily one Pod. The more restrictive `ReadWriteOncePod` mode constrains use to one Pod and requires CSI support. Verify driver capabilities before selecting a mode. Applications still need their own concurrency control when multiple replicas share data.

`volumeMode` determines whether a volume is presented as a filesystem or a raw block device. Filesystem is the default. Block mode can suit software that manages its own on-disk layout, but the application must understand a block device. Choose based on the workload and driver, not on a general assumption that raw block storage is faster or safer.

### Lifecycle and capacity

The reclaim policy controls what happens to a dynamically provisioned PV after its claim is released. `Delete` removes the backing volume when supported by the provisioner. `Retain` leaves the storage for an administrator to recover or clean up. A class without an explicit policy defaults to `Delete`. This makes a missing field a consequential lifecycle decision. For production data, document retention, backup, access control, and deletion approval together.

PVC capacity is a request and binding criterion, not a promise that every device behaves identically. Storage systems differ in latency, IOPS, throughput, topology, expansion, and failure modes. If expansion is enabled and supported, administrators can grow a claim by requesting more capacity. Kubernetes volume expansion does not shrink a volume. Monitor usage and provision headroom before an application reaches a full filesystem. A full volume can stop writes even when the Pod remains Ready.

A claim can remain Pending because no matching PV exists, a class name is wrong, the requested capacity is unavailable, an access mode cannot be satisfied, or a topology requirement conflicts with placement. Read PVC events and StorageClass details before changing the workload. Repeatedly deleting and recreating a claim can risk data or make the diagnosis harder.

## How it works in practice

The platform team defines a class for a zone-aware CSI driver. The exact provisioner and parameter values are specific to the installed driver, so the example keeps those values explicit placeholders for the operator to replace from that driver's documentation:

```yaml
apiVersion: storage.k8s.io/v1
kind: StorageClass
metadata:
  name: render-retained
provisioner: csi.example.invalid
reclaimPolicy: Retain
allowVolumeExpansion: true
volumeBindingMode: WaitForFirstConsumer
```

A workload team requests storage by class and capacity:

```yaml
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: render-cache
  namespace: media
spec:
  accessModes:
    - ReadWriteOnce
  storageClassName: render-retained
  resources:
    requests:
      storage: 80Gi
```

The engineer checks the StorageClass, PVC events, Pod scheduling events, and the resulting PV:

```sh
kubectl get storageclass render-retained -o yaml
kubectl -n media describe pvc render-cache
kubectl -n media describe pod render-worker-0
kubectl get pv -o wide
```

If the claim is Pending, events can distinguish a missing provisioner from a capacity or topology mismatch. With delayed binding, the claim may wait for a consumer Pod by design. Once the Pod is created, its node constraints and the driver's topology determine the provisioning location. If the Pod is unschedulable, inspect both its resource and affinity requirements and the volume's accessible topology. Do not remove `WaitForFirstConsumer` as a blind fix because that can bind the disk in a zone where the workload cannot run.

Before migration, the team tests the same class and claim in a nonproduction namespace. It confirms the disk appears in the intended zone, the Pod mounts it at the expected path, and the application can write and read a test object. A separate restore exercise confirms that backup and recovery work. After validating the workload, the team records the chosen class, expansion procedure, snapshot policy, retention behavior, and owner in its service catalog.

If the test namespace is removed, a retained PV can remain released for manual handling. The operator checks its claim reference and backing volume before any deletion. For ephemeral scratch data, a class with `Delete` can be appropriate, but that choice should be limited to data that is safe to recreate. Production and disposable data should not silently share a class whose reclaim behavior meets only one of those needs.

### Storage decision guide

| Need | Design choice to evaluate | Verification |
|---|---|---|
| Zone-bound block volume | CSI StorageClass with delayed binding | Pod and PV land in a compatible zone |
| Data should survive claim deletion | `Retain` reclaim policy plus recovery process | Release a test claim and inspect backing storage |
| Re-creatable scratch space | A class with `Delete` may fit | Confirm the application can rebuild data |
| Larger capacity later | Expansion-enabled class and driver | Test a PVC growth request in a safe environment |
| Shared files across replicas | Driver that supports the required mounts | Test concurrent application behavior and permissions |

### Diagnostic follow-up: decide why a claim is still Pending

A PVC for the render cache remains Pending after the team creates a consumer Pod. The claim names `render-retained`, requests 80Gi, and uses `ReadWriteOnce`. The StorageClass uses delayed binding. Read the PVC and Pod events together, then inspect the Pod's node constraints and the driver's accessible topology. If the Pod is unschedulable because its affinity excludes nodes in the volume's zone, changing the StorageClass binding mode could create a disk that the Pod still cannot use. If events instead identify a missing provisioner, confirm that the installed CSI driver and its provisioner name match the class before changing capacity.

After provisioning, verify more than the Bound status. Confirm that the PV topology is compatible with the scheduled node, the claim is mounted at the intended path, and the application can write and read a test object. A successful mount does not prove backup recovery, so retain the separate restore exercise. For retained data, review the claim reference and backing volume before any deletion. For scratch data, confirm with the workload owner that it can be recreated before selecting a deletion-oriented reclaim policy.

Record the PVC, Pod, node, StorageClass, event message, binding mode, and PV identity in the change ticket. This lets the storage and application teams distinguish provisioning, scheduling, mount, and application failures. Do not make a class change from the word `Pending` alone; delayed binding may be waiting for a consumer by design.

:::predict The claim remains Pending after its consumer Pod is created. Pod events show the Pod cannot run on nodes compatible with the volume's accessible topology. What should the operator compare before changing the StorageClass?
Compare the Pod's node and affinity constraints with the volume's accessible topology and the driver's binding events. Delayed binding may be working as designed; changing it blindly can place storage where the workload cannot run.
:::

```oca-lab
{
  "id": "cnpe-l-002-pvc-topology-diagnosis",
  "type": "branch",
  "title": "Diagnose a Pending storage claim",
  "prompt": "Use PVC, Pod, and StorageClass evidence before changing storage policy.",
  "trademark": "Illustrative Kubernetes storage administration exercise based on Kubernetes documentation. OpenCert Academy is independent of the Kubernetes project.",
  "start": "events",
  "nodes": {
    "events": {
      "prompt": "The PVC is Pending, the StorageClass uses WaitForFirstConsumer, and the consumer Pod is unschedulable because its node affinity excludes the volume's accessible zone. What should be checked next?",
      "choices": [
        {"label": "Delete the PVC and recreate it with a different reclaim policy.", "verdict": "avoid", "outcome": "The action risks changing data behavior without addressing placement.", "explain": "The evidence points to a Pod and volume topology mismatch. Confirm the workload placement requirement and driver topology first."},
        {"label": "Compare Pod affinity, eligible nodes, volume topology, and the driver's events.", "verdict": "best", "outcome": "The diagnosis follows the scheduling and provisioning boundary.", "explain": "Delayed binding waits for a consumer, but the Pod must still be schedulable where the storage can be provisioned.", "next": "decision"},
        {"label": "Remove WaitForFirstConsumer immediately so the claim binds before scheduling.", "verdict": "avoid", "outcome": "The disk could be provisioned where the workload cannot run.", "explain": "Changing binding mode is not a blind fix. Validate the driver's topology and Pod constraints first."}
      ]
    },
    "decision": {
      "prompt": "The team confirms the workload may run in either of two zones, but the claim is bound to a volume in only one. What should the change plan do?",
      "choices": [
        {"label": "Document the supported topology, test a representative claim and Pod in nonproduction, and change the class only through the reviewed driver-specific process.", "verdict": "best", "outcome": "The storage placement change is tested without risking production data.", "explain": "Use the installed CSI driver's documented parameters, verify Pod placement and mount behavior, and keep recovery and reclaim behavior explicit."},
        {"label": "Force-delete the backing volume and hope the next claim lands correctly.", "verdict": "avoid", "outcome": "The action risks data loss and does not validate scheduling.", "explain": "Check the claim reference and backing storage before any deletion. A placement issue needs a tested topology plan."},
        {"label": "Apply the same driver parameters from an unrelated cluster release.", "verdict": "avoid", "outcome": "The provisioner-specific configuration is unverified.", "explain": "Provisioner and parameter values depend on the installed driver. Confirm them against that driver's documentation."}
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Treating a PVC as a backup.** Define and test backup, restore, and retention separately.
- **Assuming `ReadWriteOnce` means one Pod.** Check the exact access-mode semantics and driver behavior.
- **Using immediate binding with zonal storage.** Consider delayed binding when Pod placement determines the correct zone.
- **Omitting the reclaim policy.** A dynamically provisioned class defaults to `Delete` when unspecified.
- **Expecting a volume to shrink.** Expansion supports growth, not reduction.
- **Deleting a Pending claim repeatedly.** Read events first and preserve evidence about the binding failure.
:::

:::exam-lens Exam focus
- Explain the relationship between PV, PVC, and StorageClass.
- Select binding behavior for topology-constrained storage.
- Distinguish volume access modes from application-level locking.
- Predict data lifecycle from reclaim policy.
- Diagnose Pending claims with events, class configuration, capacity, and topology.
:::

## Summary

- Claims request storage while volumes represent the provisioned resource.
- StorageClass parameters shape provisioning and lifecycle behavior.
- Delayed binding can coordinate zonal storage with Pod placement.
- Access modes do not replace application concurrency controls.
- Retention, backup, restore, and deletion need explicit operational procedures.
