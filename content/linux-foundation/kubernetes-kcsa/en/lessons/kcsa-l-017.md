---
id: kcsa-l-017
exam: kubernetes-kcsa
exam_version: Current public CNCF KCSA Curriculum (unversioned)
objective_ids:
- kubernetes-kcsa-2.11
lang: en
title: Protect persistent storage across its lifecycle
summary: Trace a Kubernetes storage request from claim to backing volume and protect
  data at each boundary.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/storage/persistent-volumes/
  title: Persistent Volumes
  checked: '2026-12-13'
  expect:
  - Lifecycle of a volume and claim
- url: https://kubernetes.io/docs/concepts/storage/storage-classes/
  title: Storage Classes
  checked: '2026-12-13'
  expect:
  - provisioner
  - reclaimPolicy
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
A regional health network moves a reporting database from a node-local test cluster to a managed Kubernetes environment. The database contains regulated records, and a previous test volume remained on a worker after its claim was deleted. The platform team must make the production storage path understandable, limit accidental data loss, and avoid treating Kubernetes attachment settings as encryption or access control.
:::

## What you need to know

### The request and the resource are different objects

A PersistentVolumeClaim (PVC) is a namespaced request for storage. A PersistentVolume (PV) represents a storage resource available to the cluster. A Pod references a claim, rather than naming a cloud disk directly in its container definition. This separation lets an application team request capacity while an administrator or provisioner handles the backing implementation. It also creates multiple review points: the claim, its selected class, the PV, the CSI driver, and the storage service account or cloud identity.

A claim commonly states a storage request, access mode, volume mode, and optionally a StorageClass name. A matching PV must satisfy the request and class. A dynamically provisioned volume is created through a StorageClass provisioner when the cluster supports it. A static PV may instead be prepared by an administrator. A claim that stays Pending can indicate that no matching volume or usable provisioner exists. It is not evidence that the data is encrypted or that the workload has been denied access safely.

### Access modes are not user permissions

ReadWriteOnce, ReadOnlyMany, ReadWriteMany, and ReadWriteOncePod describe how a volume may be mounted by nodes or Pods according to the volume type and Kubernetes semantics. They are used for matching and attachment decisions. They do not identify a human, authenticate a process, encrypt bytes, or replace filesystem permissions. In particular, ReadWriteOnce means read-write mounting by one node, not necessarily one Pod. ReadWriteMany is available only when the storage implementation supports it. The storage driver and backend determine actual behavior.

The API also distinguishes Filesystem and Block volume modes. A filesystem claim is mounted as a directory. A block claim is exposed as a device through `volumeDevices`. Do not infer the mode from the application's data format or from a claim name. The PV and claim must have compatible modes. A mismatch can leave a claim unbound, and an application expecting a filesystem cannot safely consume an arbitrary raw block device.

### Follow the data beyond the Kubernetes API

Kubernetes objects express desired configuration. Confidentiality and integrity also depend on the storage backend, its network path, snapshots, backups, operator credentials, and disaster recovery process. Confirm whether the backend encrypts data at rest and in transit, how keys are managed, and which identities can create snapshots or restore copies. Kubernetes access control to a PVC is one part of the boundary. A user who can create Pods in a namespace may be able to mount claims permitted there, so namespace access deserves the same review as direct volume permissions.

A CSI driver mediates Kubernetes requests to a storage system. Its privileges should be limited to the required operations and scope. Driver credentials should not be copied into application containers. Audit the driver deployment, node plugin, controller plugin, and external cloud permissions as separate components. A compromised node may have access to mounted data even if the API objects look correct. Therefore, node hardening, workload isolation, and storage controls must be reviewed together.

### Reclaim behavior changes what deletion means

A PV's reclaim policy determines what happens to the backing asset after the claim is released. With Retain, the storage asset remains for manual recovery or disposal. With Delete, the provisioner may remove the backing storage. The exact effect depends on the provisioner and storage system. A Released PV is not automatically equivalent to securely erased data. Teams should test the full lifecycle with non-sensitive data and confirm provider behavior before relying on deletion for destruction.

StorageClass configuration can define a reclaim policy for dynamically provisioned volumes. A class can also specify a provisioner and parameters. Treat class names as policy selectors, not merely performance labels. A workload that accidentally uses a default class could receive a different durability, locality, or deletion behavior than intended. Review class changes as production changes and understand which existing claims are affected by supported updates.

| Control | What it governs | What it does not prove |
|---|---|---|
| PVC access mode | Requested mount capability and binding compatibility | Identity, encryption, or application authorization |
| StorageClass | Provisioning implementation and class-specific behavior | That every claim selects the intended class |
| PV reclaim policy | Handling of backing storage after claim release | Secure erasure or backup retention |
| Filesystem ownership and mode | Access checks inside a mounted filesystem | Protection from node administrators or backend operators |
| Backend encryption and key policy | Storage confidentiality under defined threat conditions | Correct Pod authorization or safe key custody |

## How it works in practice

A platform engineer reviews a new claim for a reporting service. The cluster has a StorageClass named `encrypted-retain`; its actual provisioning and encryption properties must be verified with the storage administrator. The following claim expresses the workload request but does not itself configure encryption.

```yaml
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: report-data
  namespace: reporting
spec:
  accessModes:
    - ReadWriteOnce
  volumeMode: Filesystem
  storageClassName: encrypted-retain
  resources:
    requests:
      storage: 40Gi
```

The engineer first checks that the namespace and StorageClass are correct, then inspects the claim and bound PV:

```sh
kubectl -n reporting get pvc report-data
kubectl -n reporting describe pvc report-data
kubectl get pv
kubectl describe pv <bound-pv-name>
kubectl get storageclass encrypted-retain -o yaml
```

These read commands show Kubernetes object state. They do not establish that the external storage system uses the expected encryption key or that deletion destroys the asset. The change ticket should identify the CSI provisioner and include a separate confirmation of backend encryption, backup policy, and reclaim behavior. If the PVC remains Pending, review events and determine whether the class exists, its provisioner is healthy, and requested properties can be satisfied. Do not solve an unexplained pending claim by switching to a broad hostPath directory.

Before a production rollout, use a disposable test claim to exercise creation, Pod mount, snapshot or backup, restore, claim deletion, and PV release. Record which action deletes the backing asset. Test recovery using a new namespace or cluster where practical. The purpose is to verify the documented operational behavior, not to expose production data. Ensure the application uses a dedicated service identity and that namespace users who can create Pods are authorized to access this data set.

For data that must be preserved through workload replacement, keep the claim lifecycle separate from the Pod lifecycle. A Deployment can be recreated while the claim persists. For stateful workloads, use a controller and storage design appropriate to the application. Do not assume a replica count alone creates a consistent database backup. Coordinate database-level consistency, volume snapshots, and restore validation.

## Worked incident: evidence before change

A finance application team requests deletion of a PersistentVolumeClaim after a test migration. The claim is Bound to a volume with a retention policy, and the storage team says the external array still contains the test data. A second engineer assumes deleting the claim also erases the backend immediately. The platform operator checks the claim, its bound volume, reclaim policy, and storage team's documented backend process before approving the request. The claim is namespaced and represents a request to storage; it is not itself proof that every byte in the external system has been erased. The volume's reclaim behavior determines what Kubernetes does after claim release, while the storage backend may have its own lifecycle. The test data is confirmed to contain a copied customer export, so the team pauses deletion until data ownership and sanitization are confirmed. Storage staff verify the target volume identifier against the change record and complete the approved backend cleanup. Only then does the application owner remove the test claim and report the resulting volume state. The operator retains the evidence that maps the claim to the volume and the backend confirmation. A competing concern is that the claim might still be needed by a rollback workload; the team checks active Pod references and the migration sign-off first. This resolution avoids both accidental loss of rollback data and false assurance from an API object disappearing. The key operational distinction is that claim deletion, volume reclaim behavior, and physical backend data handling are related steps with separate evidence and owners.

:::predict A Bound claim is slated for deletion, but it references a volume with a retention policy and the storage team confirms copied customer data remains on the backend. What must be established before deleting the claim?
Confirm the claim-to-volume mapping, check active Pod and rollback references, and obtain the storage team's approved backend cleanup confirmation before claim removal. The claim's disappearance alone does not prove that retained backend data was erased.
:::

:::warning Common pitfalls
- **Treating ReadWriteOnce as a single-Pod authorization rule.** It describes a mounting mode with node semantics. Review workload identity and namespace permissions separately.
- **Assuming a claim name proves encryption.** Inspect the StorageClass, CSI configuration, backend settings, and key management evidence.
- **Deleting a PVC to erase regulated records.** Reclaim behavior is provisioner-specific. Verify secure disposal with the storage owner.
- **Using hostPath as a shortcut for persistent data.** It ties data to a node path and weakens portability and isolation. Use an approved storage class or managed volume design.
- **Confusing a successful bind with a successful backup.** Binding only connects the claim and PV. Test independent recovery from a known-good backup.
- **Sharing a claim without checking application consistency.** Mountability does not make concurrent writes safe for every database or filesystem.
:::

:::exam-lens Exam focus
- Distinguish a PVC request from the PV resource that satisfies it.
- Interpret access modes as mount capabilities, not identity or encryption controls.
- Trace dynamic provisioning through a StorageClass and its provisioner.
- Explain how reclaim behavior affects the backing asset after a claim is released.
- Identify storage security as a combination of Kubernetes, CSI, node, backend, and key controls.
:::

## Summary

- Pods consume storage through claims, while PVs represent cluster storage resources.
- Access modes and volume modes affect matching and consumption, not user identity.
- StorageClass and CSI behavior should be reviewed as part of the data security boundary.
- Reclaim policy is not proof of secure erasure.
- Test backup, restore, and deletion behavior before placing sensitive data in a new class.
- Namespace and node access can expose mounted data even when the claim is configured correctly.
