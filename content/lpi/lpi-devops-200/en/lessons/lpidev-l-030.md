---
id: lpidev-l-030
exam: lpi-devops-200
exam_version: 2.0 (objectives 2.0.0)
objective_ids:
- lpi-devops-200-703.2
lang: en
title: Keep application data beyond a Pod lifecycle
summary: Connect workloads to persistent storage through claims and understand the lifecycle decisions that protect
  data.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/storage/persistent-volumes/
  title: Persistent Volumes (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Each PVC contains a spec and status, which is the specification and status of the claim
- url: https://kubernetes.io/docs/tutorials/stateful-application/mysql-wordpress-persistent-volume/
  title: WordPress and MySQL with Persistent Volumes (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Deploying WordPress and MySQL with Persistent Volumes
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
A regional records office restarts its document indexer after a node replacement and finds that the local cache directory is empty. The cache is safe to rebuild, but the same Deployment also writes an audit queue that must survive Pod replacement. The operations team must separate disposable container storage from durable storage and verify how the cluster binds a request to an actual volume.
:::

## What you need to know

### Pod filesystems and persistent storage

Container filesystems are part of a container image and its writable layer. They are useful for temporary files, caches, and process-local state, but they are not a durable storage contract for a workload. When a Pod is replaced, a new Pod can run on a different node with a fresh writable layer. Data that must survive replacement needs an appropriate volume or external data service.

A Pod volume makes storage available to one or more containers in that Pod. The volume's lifetime depends on its type. An `emptyDir` is created for a Pod and can share data between containers in that Pod, but it does not preserve data when the Pod is removed. Persistent storage uses a PersistentVolume (PV) and a PersistentVolumeClaim (PVC), or a storage implementation that provisions a PV in response to a claim.

A PV represents storage made available to the cluster. It has a lifecycle independent of an individual Pod. A PVC is a namespaced request for storage by a workload. It describes needs such as capacity, access mode, and sometimes a StorageClass. Kubernetes binds a compatible available PV to the claim, or a provisioner may create one dynamically when the claim requests a suitable class. A Pod references the claim by name in its volume declaration.

### Binding, classes, and access

The StorageClass identifies a provisioner and parameters for dynamic volume creation. The cluster administrator or platform team configures available classes. A claim can request a class explicitly. Depending on cluster configuration, a default StorageClass can be assigned to claims that omit the class. Do not assume a particular class exists; inspect the cluster and the platform documentation before applying a storage manifest.

Capacity requests and access modes influence matching and use. Access modes describe how a volume may be mounted by nodes or workloads. They do not always imply application-level locking or safe concurrent writes. The storage driver and backend determine actual behavior and supported capabilities. A database sharing one volume across replicas, for example, needs an application design and storage mode that safely support that arrangement. A PVC being bound is not proof that the application can safely write concurrently.

The reclaim policy affects what happens to a PV after its claim is released. Policies and provisioner behavior should be reviewed before deleting a PVC. A retained asset may need manual cleanup, while deletion-oriented behavior can remove underlying storage depending on the provisioner. Backups and recovery testing remain necessary. Kubernetes object deletion is not a backup strategy.

| Storage choice | Typical use | What happens when the Pod is removed |
|---|---|---|
| Container writable layer | Temporary process files | Data is not a durable workload record |
| `emptyDir` | Scratch data shared in one Pod | Volume ends with that Pod |
| PVC backed by a PV | Data that must outlive a Pod | Claim and volume lifecycle govern storage |
| External database or object store | Shared service data | Managed by that service's own lifecycle |

### Workload identity and storage

A Deployment creates interchangeable Pods. Each replacement Pod can mount a claim, but that does not make the application state stateless or make concurrent attachment safe. A single shared claim might be appropriate for a read-only dataset or a storage backend that supports the intended access pattern. A database with per-instance identity often needs a StatefulSet and per-replica claims, plus application-level replication and backup design.

The volume mount path in a container determines where the application sees the mounted data. A mount can hide files that were present at that path in the image. Choose a dedicated directory and ensure the process has the required permissions. Storage capacity, ownership, filesystem semantics, topology, and attachment limits can all affect whether a Pod starts. When a Pod remains pending, inspect PVC state and events as well as scheduler messages.

## How it works in practice

The records office requests a 20 GiB claim from the cluster's reviewed class named `standard-rwo`. That class name is an example, not a universal Kubernetes default. Confirm the real class and its provisioner before using it. The claim requests read-write access from one node at a time; it does not establish a cross-node shared-write design.

```yaml
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: audit-queue
  namespace: records
spec:
  accessModes:
  - ReadWriteOnce
  storageClassName: standard-rwo
  resources:
    requests:
      storage: 20Gi
```

The workload refers to the PVC by name:

```yaml
spec:
  template:
    spec:
      containers:
      - name: indexer
        image: registry.example.invalid/records/indexer:3.8
        volumeMounts:
        - name: audit-data
          mountPath: /var/lib/indexer/audit
      volumes:
      - name: audit-data
        persistentVolumeClaim:
          claimName: audit-queue
```

Apply the claim first and inspect its state:

```sh
kubectl apply -f audit-queue.yaml
kubectl -n records get pvc audit-queue
kubectl -n records describe pvc audit-queue
```

If the claim remains `Pending`, check its requested class, capacity, access mode, provisioner health, and events. A dynamically provisioned volume may require a compatible node topology or backend capacity. Avoid deleting and recreating the claim as a first response because doing so can affect data or obscure the original issue.

After the claim is bound, deploy the workload and verify that the Pod mounts it successfully. Check Pod events for mount or attachment failures, then verify the application's own read and write behavior. A healthy Pod condition alone does not establish that the correct data directory is mounted or that writes are durable. For a stateful service, include a controlled backup and restore test in operations procedures.

Before a migration or decommission, record which claim and volume back the data, who owns backups, and what the reclaim policy does. Review the effect of deleting the workload separately from deleting its claim. A Deployment can be removed while a PVC remains, depending on manifest and cleanup actions. Preserve data intentionally, and dispose of it through the approved retention process when it is no longer required.

### Diagnostic follow-up

The `audit-queue` claim is `Bound`, yet the indexer reports that its audit directory is empty after a Pod replacement. Binding confirms a storage relationship; it does not prove that the new Pod mounted the intended claim at the path the application uses. Compare the Deployment's volume claim reference and `volumeMounts` path with the application's configured directory. Inspect Pod events for mount or attachment errors, and check whether the application writes to a different path inside the container. Avoid deleting the claim or recreating the volume while data ownership is unclear. After correcting a reviewed workload path, perform a controlled write and read, and verify recovery with the documented backup process.

:::predict The PVC is `Bound`, but the replacement indexer reports an empty audit directory. What should be checked before touching the claim?
Verify the Pod's claim reference, mounted path, mount events, and application's configured data directory. `Bound` does not prove the application is using that volume. Preserve the claim until the data path and backup implications are understood, then verify a controlled read and write.
:::

:::warning Common pitfalls
- **Writing important state only to the container layer.** A replacement Pod may start with a clean writable layer. Put durable data on an appropriate volume or external service.
- **Using `emptyDir` for data that must survive Pod removal.** It is useful for Pod-scoped scratch space, not durable records.
- **Assuming the example StorageClass exists.** Class names and capabilities are cluster-specific. Inspect actual StorageClasses and platform documentation.
- **Treating a claim as proof of safe shared writes.** Access modes and drivers have defined limits. Validate application concurrency and backend behavior.
- **Deleting a claim to fix a pending Pod.** This can destroy or detach useful data. Read PVC events and inspect provisioning first.
- **Equating `Bound` with a tested backup.** Binding confirms a storage relationship, not recoverability. Test restoration through the documented process.
:::

:::exam-lens Exam focus
- Distinguish temporary container or Pod storage from persistent storage.
- Explain the relationship between PVC requests, PV resources, and StorageClasses.
- Identify the claim reference and mount path in a workload manifest.
- Diagnose a Pod waiting for storage by checking claim state and events.
- Recognize that storage access modes do not replace application concurrency design.
:::

## Summary

- A container writable layer is not a durable data contract for a replaceable Pod.
- A PVC requests storage and binds to a PV or triggers dynamic provisioning.
- StorageClass names and driver capabilities depend on cluster configuration.
- A Pod mounts a claim at a path that the application uses.
- Claim deletion and reclaim behavior can affect persistent data.
- Backups must be restored in a controlled test to demonstrate recovery.
