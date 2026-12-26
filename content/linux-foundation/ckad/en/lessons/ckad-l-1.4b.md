---
id: ckad-l-1.4b
exam: ckad
exam_version: CKAD curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- ckad-1.4
lang: en
title: Persistent claims for application data
summary: Use a PVC to decouple an application Pod from its storage request, then verify
  binding and mount behavior.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/storage/persistent-volumes/
  title: Persistent Volumes (Kubernetes)
  checked: '2026-12-12'
  expect:
  - A PersistentVolumeClaim (PVC) is a request for storage by a user
- url: https://kubernetes.io/docs/concepts/storage/volumes/
  title: Volumes (Kubernetes)
  checked: '2026-12-12'
  expect:
  - Kubernetes volumes provide a way for containers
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
A regional clinic runs a queue processor that writes completed jobs to a local container path. During a node replacement, the Pod is recreated elsewhere and the queue disappears. The platform ticket asks for durable storage that survives Pod replacement, while keeping the application manifest independent of a provider-specific disk name. This lesson builds the request, checks the binding, mounts the claim, and traces what the administrator must verify before closing the change.
:::

## What you need to know

### A claim describes a request, not a disk

A PersistentVolumeClaim (PVC) is a namespaced request for storage. It asks for capacity, access modes, and optionally a StorageClass. A PersistentVolume (PV) represents the provisioned storage resource. The claim and volume bind when their requirements match. With dynamic provisioning, a StorageClass can cause a matching PV to be created for a claim. With static provisioning, an administrator creates PVs first and claims select compatible capacity and access. This separation lets an application team state what it needs without embedding a cloud disk identifier in its Pod template.

The requested capacity is not a promise that every backend can expand later. Expansion depends on the StorageClass and driver. The request should be sized from workload behavior and operational retention needs. Access modes express how a volume may be mounted, but they do not themselves guarantee that an application can safely write concurrently. Application-level locking and filesystem semantics remain relevant. Read the backend and driver documentation before assuming that two writers can coordinate correctly.

### Binding and namespace boundaries

PVCs are namespaced objects. A Pod references a claim by name in its own namespace. A PV is cluster scoped. The control plane binds one claim to a suitable volume, and the claim normally has a single bound volume. A claim that stays Pending can indicate no available PV, a requested class that has no provisioner, incompatible capacity, or an access-mode mismatch. Inspect the claim events and StorageClass before changing the application. Creating another Pod does not repair an unsatisfied storage request.

A StorageClass describes a class of dynamically provisioned storage. Leaving storageClassName unset can select a default class when one is configured. An explicit class makes intent clearer but ties the manifest to a class name that must exist in the target cluster. For portable exercises, inspect available classes first. The PVC manifest should reflect the cluster's advertised capability, not a guessed provider convention. In an exam task, the supplied cluster state is authoritative for available classes.

### Pod lifecycle and retained data

A volume is available to containers through a Pod volume and a container mount. For persistent storage, the Pod volume references the claim. Replacing a Pod with another Pod that uses the same claim can preserve the data, subject to the backend and access mode. Deleting a Pod is not the same operation as deleting the claim. Deleting a claim can trigger reclaim behavior on the PV, governed by the PV reclaim policy and provisioner. Never treat a PVC as disposable merely because its consumer Pod is disposable.

A Deployment template can refer to a claim by name. That is suitable when replicas can share the same claim according to the storage backend's capabilities. It may be unsuitable when each replica needs its own independent volume. Stateful workloads often need per-replica claims through a StatefulSet volumeClaimTemplate, but that is a different controller choice. The objective here is to reason about persistent versus ephemeral storage and the Pod volume wiring, not to assume every Deployment should share one writable directory.

### Mount paths are part of the application contract

The Pod volume name is an internal reference. The container's volumeMount names that volume and supplies the path visible inside the container. A correct claim can still appear empty to the process if the mount path is wrong, or can obscure image files that were already present at that path. Mounting a volume does not copy the image's existing directory contents into the storage backend. Check the image's expected data directory and permissions before selecting the mount path.

Filesystem ownership is another runtime concern. A process running as a non-root UID may receive permission denied even after the claim is Bound and mounted. Security context settings and storage driver behavior affect ownership handling. Confirm access with a small controlled write by the application identity when the task requires proof of usable storage. The API reporting a mounted Pod is not equivalent to the application being able to persist its data.

## How it works in practice

The service owner provides the claim name `queue-data`, requests 8 GiB, and confirms that the cluster has a default StorageClass. The namespace is `clinic`. First inspect classes and claims, then create the PVC and verify its phase before touching the Deployment.

```bash
kubectl get storageclass
kubectl -n clinic get pvc
kubectl -n clinic apply -f queue-pvc.yaml
kubectl -n clinic describe pvc queue-data
```

```yaml
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: queue-data
  namespace: clinic
spec:
  accessModes:
    - ReadWriteOnce
  resources:
    requests:
      storage: 8Gi
```

Add a volume to the Pod template and mount it at the application's documented data directory. The volume name is arbitrary but must match in both locations.

```yaml
spec:
  template:
    spec:
      containers:
        - name: worker
          image: registry.example.invalid/clinic/queue-worker:v4
          volumeMounts:
            - name: queue
              mountPath: /var/lib/queue
      volumes:
        - name: queue
          persistentVolumeClaim:
            claimName: queue-data
```

Apply the workload change, wait for the new Pod, inspect events, and verify a write using the application’s normal health or diagnostic path. If the PVC remains Pending, diagnose the claim and class before editing the Pod. If the Pod is Running but writes fail, inspect mount location, process identity, and volume events. A rollout alone cannot prove the data path works.

| Choice | Lifetime and coupling | Appropriate use |
|---|---|---|
| PVC backed volume | Data is managed separately from a Pod; backend behavior controls persistence | Queues, uploads, or database files that must outlive a Pod |
| `emptyDir` | Created for a Pod and removed when that Pod is removed from its node | Scratch space shared by containers in one Pod |
| `hostPath` | Directly tied to a node path and its local state | Narrow node-level integrations, with explicit portability risk |

A PVC is not a backup. Replication, snapshots, restore tests, and retention are separate operational controls. The exam may ask which primitive preserves data across a Pod replacement, but real operations also ask how the data is recovered after backend failure. Treat those as separate questions and avoid inferring backup guarantees from a Bound phase.

:::predict The `queue-data` claim is `Bound`, and its Pod is Running, but the worker reports `permission denied` writing `/var/lib/queue`; the process runs as UID 1001 and the volume mounts there. What evidence separates a binding failure from an application access failure?
Inspect the Pod's volume mount and events, then check the mounted directory's ownership and permissions against UID 1001 and the storage driver's behavior. `Bound` shows that the claim matched storage, and Running shows the Pod started, so neither proves the process can write. A wrong mount path remains possible, but the reported path and declared mount make filesystem access the leading check. Verify with a controlled write as the application identity before changing claim size, access mode, or deleting data.
:::

:::warning Common pitfalls
- **Choosing a PVC by habit for scratch data.** Temporary caches can use `emptyDir`; persistent provisioning adds lifecycle and scheduling constraints.
- **Reading Bound as proof of application access.** Check the Pod mount and a representative application write.
- **Assuming the claim creates a disk in every cluster.** Dynamic provisioning requires a suitable StorageClass and provisioner.
- **Deleting the claim with a failed Pod.** A claim may own valuable state and deletion can invoke reclaim behavior.
- **Using one shared claim for independent replicas.** Confirm access semantics and application consistency before sharing writes.
- **Mounting over packaged application files.** Choose a data path that does not hide required image content.
:::

:::exam-lens Exam focus
- Distinguish the namespaced PVC request from the cluster-scoped PV resource.
- Identify whether dynamic provisioning is available through a StorageClass.
- Wire a claim through a Pod volume and matching container mount.
- Diagnose Pending claims from class, capacity, access mode, and events.
- Separate Pod replacement from claim deletion and backup policy.
:::

## Summary

- A claim asks for storage; it is not itself the storage backend.
- A StorageClass may enable dynamic provisioning, while static binding uses pre-created PVs.
- A Pod references a PVC by name in its namespace.
- Verify both binding and successful application access.
- Claim deletion and backend reclaim behavior need deliberate handling.
