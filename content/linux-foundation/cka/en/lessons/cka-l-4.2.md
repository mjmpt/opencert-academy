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
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/storage/persistent-volumes/
    title: "Persistent Volumes (Kubernetes)"
    checked: 2026-12-23
    expect: ["ReadWriteOncePod", "single node"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/storage/storage-classes/
    title: "Storage Classes (Kubernetes)"
    checked: 2026-12-23
    expect: ["StorageClass provides a way for administrators to describe the classes of storage they offer"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/storage/volumes/
    title: "Volumes (Kubernetes)"
    checked: 2026-12-23
    expect: ["ephemeral volumes", "secret"]
  - url: https://v1-37.docs.kubernetes.io/docs/tasks/administer-cluster/change-pv-reclaim-policy/
    title: "Change the Reclaim Policy of a PersistentVolume (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["kubectl patch pv", "Released phase"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief A maintenance window with three storage requests
The reporting service writes temporary files while it builds a report. A second workload reads the resulting reference dataset from replicas on different nodes. An administrator also needs to preserve an existing database volume during a migration. Decide what should survive Pod replacement, which workloads need simultaneous access, and which storage asset must survive deletion of its claim.
:::

## Choose storage by what needs to survive

A Pod can give multiple containers access to an `emptyDir` for intermediate files. Kubernetes creates the directory for the Pod on its assigned node. A container can restart inside that Pod and still read its files. Once the Pod is removed from the node, its `emptyDir` data is deleted. This suits the reporting scratch space when a replacement Pod can regenerate the report. It would be a poor fit for the only copy of a reference dataset because a rollout or eviction can replace the Pod.

A PVC refers to storage that has an independent lifecycle. The dataset and database can each use a claim backed by a PV from a storage system whose capabilities match the workload. Moving data to a claim addresses the Pod lifetime question. The reclaim policy answers a separate question about removing the claim itself. Neither choice documents a backup or confirms that the application can recover following a storage outage.

Volume mode controls the interface the Pod sees. `Filesystem`, the default volume mode, can be mounted in a container at a path. `Block` can expose the device directly to software that expects raw block access. In the Pod, the first is referenced through `volumeMounts` and the second through `volumeDevices`. Match the volume mode to the actual application configuration and the supported storage driver. The choice between Filesystem and Block does not specify whether other nodes can use the same volume.

## Match the access mode to clients and driver capabilities

Counting Pods alone can lead to the wrong choice. Start with the number of nodes expected to use the volume at the same time and whether each client needs to write. Check which access modes the driver and backend support. The [Kubernetes PV reference](https://v1-37.docs.kubernetes.io/docs/concepts/storage/persistent-volumes/#access-modes) describes the modes and explains why their names are insufficient to predict every mount behavior.

| Claim access mode | Intended mounting pattern | Review question |
|---|---|---|
| `ReadWriteOnce` | Read-write from a single node | Could two Pods run on that same node? |
| `ReadOnlyMany` | Read-only access by multiple nodes | Does the backend permit the sharing and enforce read-only use? |
| `ReadWriteMany` | Read-write access by multiple nodes | Can the backend and the application handle concurrent writers? |
| `ReadWriteOncePod` | A single Pod in the cluster can mount the volume | Does this CSI deployment support the single-Pod mode? |

`ReadWriteOnce` does not enforce one Pod. Several Pods on the same node may be able to use that volume. For a strict single-Pod mount, use `ReadWriteOncePod` on a supported CSI volume and check that the CSI components meet the documented requirements. This distinction matters during upgrades, when a replacement Pod can exist while an old Pod is terminating. The storage mode also cannot replace the application's own database coordination or consistency protocol.

Access modes help Kubernetes match claims and volumes. `ReadOnlyMany` alone does not guarantee that writing is impossible after mounting. Set `readOnly: true` on the relevant mount when containers only need to read, and use backend permissions or a read-only export where write prevention must be enforced beyond one container. Test access from the intended client locations using the expected identity. A successful attach on one node only demonstrates that specific attachment.

:::predict A database uses ReadWriteOnce. Two Pods land on the same node during an update. Which setting would constrain the mount to a single Pod on compatible storage?
Choose `ReadWriteOncePod` on a compatible CSI volume. `ReadWriteOnce` restricts read-write mounting to one node, so two Pods on that node can still use the volume. `ReadWriteOncePod` restricts it to a single Pod across the cluster.
:::

## Inspect and change the reclaim policy before a migration

A dynamically provisioned PV inherits its reclaim policy from the StorageClass. `Delete` is the default when the class does not specify a reclaim policy. On storage that supports it, a PV using Delete is removed along with its backing storage as part of reclamation. `Retain` preserves the storage for an administrator to handle. Once its claim is gone, that PV can be Released and still hold the previous data. A Released PV is distinct from an Available PV that can take a new claim.

For an existing volume, the authoritative setting is on that PV. Editing a class for future provisioning does not set the policy on the already provisioned asset. The [Kubernetes reclaim policy task](https://v1-37.docs.kubernetes.io/docs/tasks/administer-cluster/change-pv-reclaim-policy/) documents a patch on the PV itself. The command below uses the example ticket's claim and namespace to identify the volume before applying the task's patch. Run the mutation only on a bound practice volume you control and intend to retain.

Review the difference when planning the three workloads. The report builder can rerun against original inputs, so its scratch writes can disappear with the Pod. A read-only dataset exported by a storage team can outlive every application Pod even when the application team has no authority to alter the export. For the database, follow the binding to the existing storage record and confirm the retention decision with its owner before any change on the claim. Confirm the application owner can identify a viable recovery copy and explain which transaction or recovery point it represents. A reference dataset and a database can both survive Pod replacement while requiring very different evidence for a storage migration.

```bash
pv_name="$(kubectl get pvc database-data -n reporting -o jsonpath='{.spec.volumeName}')"
if [ -n "$pv_name" ]; then
  kubectl get pv "$pv_name"
  kubectl patch pv "$pv_name" -p '{"spec":{"persistentVolumeReclaimPolicy":"Retain"}}'
  kubectl get pv "$pv_name" -o jsonpath='{.spec.persistentVolumeReclaimPolicy}{"\n"}'
fi
```

Record the PV name and claim reference before any change on a work cluster. With the verified bound PV name, the final command should print `Retain` if the patch succeeded. Check that the bound claim reference remains the intended one. The example changes only the policy. There is no need to delete the claim to verify the setting, and deliberately deleting a production claim can interrupt writes or discard data under another reclaim policy. Rehearse an actual release and recovery only in an authorized environment with a known test dataset.

If a retained volume is eventually released, identify the storage asset and its owner before any reassignment. Verify a recovery copy independently and follow the backend's process for copying, cleaning, or retiring the asset. Drivers can create extra storage objects or account charges, so assign responsibility for retention and eventual cleanup in the migration ticket. A volume retained by policy may still fail with its underlying storage, which is why the recovery copy needs a separate verification step.

:::exam-lens Pick the lifetime, interface, access, and reclaim policy separately
Use the Pod lifecycle for scratch data, driver capability for access mode, and the bound PV's reclaim policy to determine what happens after claim deletion. Verify the policy directly on the object that owns it.
:::
