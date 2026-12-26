---
id: kcn-l-orch-4b
exam: kcna
exam_version: Updated KCNA domains and competencies, effective no earlier than 2025-11-24
objective_ids:
- kcn-orch-4
lang: en
title: CSI volumes and storage lifecycle
summary: Choose between durable and ephemeral volumes, and diagnose the CSI path from claim to mount.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/storage/volumes/
  title: Volumes
  expect:
  - Container storage interface
  - emptyDir
  - persistentVolumeClaim
  checked: '2026-12-12'
- url: https://kubernetes.io/docs/concepts/storage/ephemeral-volumes/
  title: Ephemeral Volumes
  expect:
  - generic ephemeral volumes
  - Pod lifecycle
  - volumeClaimTemplate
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
A media processing team runs workers that need scratch space for temporary transcoding files and a separate directory for job metadata that must survive a worker replacement. During a cluster upgrade, one worker starts but its durable mount is absent. The operator must distinguish a Pod volume lifecycle issue from a CSI provisioning or node mount problem before the team retries jobs.
:::

## What you need to know

### A Pod volume is a source abstraction

Kubernetes exposes storage to containers through volumes. A Pod declares a volume source and containers mount that volume at a path. Multiple containers in one Pod can mount a shared volume, which is useful for a sidecar that reads files produced by an application container. The volume source determines where data lives and how long it remains available. A mount path alone does not establish durability.

A container's writable layer is tied to that container instance. If the container is replaced, data written only to that layer is lost. A Pod volume can give containers a shared or separately managed filesystem. Some volume types are ephemeral and follow the Pod lifecycle. Others connect to persistent storage managed through a PV and PVC. Select based on the data's required lifetime, not just on the fact that the application writes files.

### Temporary data with emptyDir

`emptyDir` creates an initially empty directory for a Pod. Its contents survive a container crash and restart while the Pod remains on the node, but are removed when the Pod is removed from that node. It is appropriate for scratch files, caches that can be rebuilt, and data shared between containers in one Pod. It is not a suitable location for records that must survive Pod rescheduling.

By default, an `emptyDir` uses the medium backed by the node's storage. A memory-backed `emptyDir` uses a tmpfs. Memory-backed files count against memory limits in relevant configurations, so a large scratch workload can contribute to memory pressure or termination. Set a size limit when that matches the workload and cluster policy. The limit is a control on temporary use, not a reservation of capacity. Operators should account for node disk pressure and cleanup behavior as well.

### Generic ephemeral volumes

A generic ephemeral volume lets a Pod template describe a volume claim that is created and deleted with the Pod. Kubernetes creates a PVC from the embedded claim template, and normal storage provisioning can supply it. This combines a Pod-scoped lifecycle with StorageClass provisioning. It differs from `emptyDir`: the backing medium may be network or block storage provided by the configured driver, rather than a directory on the node.

The Pod author still needs to understand provisioning, topology, capacity, and storage class behavior. A generic ephemeral volume is temporary in its association with the Pod, but the backend and reclaim behavior matter if a Pod fails or is deleted. Verify the generated claim and events when diagnosing provisioning. Do not assume the temporary label means no durable backend resource was involved.

CSI drivers implement storage integration through the Container Storage Interface. Kubernetes components and the driver cooperate to provision, attach, mount, and sometimes expand volumes. A StorageClass typically names a CSI provisioner and may supply driver parameters. The exact supported features depend on the driver and its version. Kubernetes API objects expose common configuration points, but they do not make all vendors' capabilities identical.

### Stateful workloads and stable claims

A StatefulSet can provide stable identities and stable storage associations for replicas. Its `volumeClaimTemplates` create a PVC for each StatefulSet Pod ordinal. The claim is not an ordinary scratch directory: it is intended to remain associated with the replica across Pod replacement. This is useful when each database or queue replica needs its own data directory. It does not configure replication, quorum, database backup, or application recovery; those remain workload responsibilities.

Compare this model with a Deployment using one shared PVC. A shared claim may be appropriate for a shared filesystem workload when the volume supports the required access pattern. It may be incompatible with a block volume limited to one node or unsuitable for applications that require independent data per replica. Stateful identity plus individual claims gives each replica a distinct storage request, while a shared claim intentionally exposes common storage.

### Diagnose the storage path in layers

When a Pod cannot use its volume, separate the API binding stage from scheduling, attachment, mount, and application access. A PVC can be Pending because no storage was provisioned or a delayed binding decision awaits a consumer. A Pod may then be unschedulable because the selected volume is constrained to another zone. Once scheduled, a CSI attach or mount operation can fail on the selected node. Finally, a mounted filesystem can still be unwritable because of ownership, permissions, filesystem behavior, or a full volume.

Use object status and events as evidence. Inspect the claim, Pod, and relevant node events. For CSI-backed volumes, check driver Pods and controller or node plugin logs using the platform's operational procedures. Avoid deleting PVs or claims while diagnosing; those actions can trigger reclaim behavior or discard evidence. If only one node fails, compare driver health and mount events on that node with a working node. If all consumers fail, inspect shared provisioner configuration and backend availability.

### Resize, snapshots, and recovery

Capacity expansion depends on StorageClass configuration, provisioner support, and filesystem behavior. Volume snapshots also require compatible snapshot support and controller components. A snapshot object is not automatically an application-consistent backup. Databases may need quiescing or native backup procedures to ensure a coherent restore point. Test restoration into an isolated claim and verify application-level integrity.

A storage lifecycle plan covers creation, binding, mounting, expansion, backup, restore, release, and eventual deletion. The API objects help express parts of that plan. Operators should still know who owns each resource, which policy applies on release, and how to recover data if a rollout or node fails.

## How it works in practice

The processing Pod uses node-backed scratch space and a separate claim for metadata. This manifest excerpt shows the distinction. The claim named `job-metadata` must already exist or be created through the deployment's storage process.

```yaml
apiVersion: v1
kind: Pod
metadata:
  name: transcode-worker
  namespace: media
spec:
  containers:
    - name: worker
      image: example.invalid/transcoder:v4
      volumeMounts:
        - name: scratch
          mountPath: /work/tmp
        - name: metadata
          mountPath: /var/lib/jobs
  volumes:
    - name: scratch
      emptyDir:
        sizeLimit: 2Gi
    - name: metadata
      persistentVolumeClaim:
        claimName: job-metadata
```

The image hostname is a documentation placeholder. In a real change, the operator confirms the image and the class against approved deployment records. After applying the Pod, inspect `kubectl describe pod transcode-worker -n media` for scheduling and mount events, and inspect `kubectl get pvc -n media` for claim state. If the Pod is Pending with an unbound claim, follow the PVC events. If it is scheduled but reports a mount failure, check the CSI driver and node-specific events. If the mount exists but writes fail, test the process user and filesystem permissions from the container without printing sensitive data.

For a StatefulSet, use `volumeClaimTemplates` when each replica needs its own claim. Check the generated claim names and binding after a scale-up. Scaling down does not mean that stored application data is safe to delete; follow the StatefulSet and backend retention policy. Record the expected claim lifecycle in the change plan so a later operator does not mistake a retained claim for abandoned capacity.

## Comparison

| Volume pattern | Data lifetime | Typical use | Main operational concern |
|---|---|---|---|
| Container writable layer | Container instance | Disposable local writes | Lost when container is replaced |
| `emptyDir` | Pod on its node | Scratch and shared temporary files | Node pressure and Pod removal clear data |
| Generic ephemeral claim | Pod-associated claim | Temporary storage from a provisioner | Driver, topology, and claim cleanup behavior |
| PVC in a Pod | Independent claim lifecycle | Durable application data | Reclaim policy, backup, and restore |
| StatefulSet claim template | Per-replica stable claim | Stateful replicas with separate data | Application replication and retained claims |

:::warning Common pitfalls
- **Putting durable records in `emptyDir`.** It follows the Pod on a node and is cleared when that Pod leaves the node. Use a persistent claim for data that must outlast the Pod.
- **Assuming a CSI driver makes every feature available.** Confirm the installed version supports the needed provisioning, topology, expansion, or snapshot behavior.
- **Treating a generic ephemeral claim as equivalent to `emptyDir`.** It has a claim and provisioner path, so inspect its PVC and backend behavior.
- **Using one shared volume for independent replicas.** Confirm access capability and application consistency requirements; per-replica claims may be the correct design.
- **Deleting storage objects before collecting events.** Preserve status and logs first, then follow the documented recovery procedure.
- **Calling a snapshot a tested backup.** Restore it and check application integrity using the actual recovery process.
:::

:::exam-lens Exam focus
- Match volume types to the data lifetime required by a workload.
- Recognize the distinct lifecycle of `emptyDir`, generic ephemeral claims, and persistent claims.
- Understand how CSI drivers connect Kubernetes storage objects to provisioners and nodes.
- Diagnose failures in order: claim, scheduling, attach or mount, then application permissions.
- Identify the role of StatefulSet claim templates without assuming they provide application replication.
:::

:::predict After a node replacement, a worker mounts its `emptyDir` scratch path but cannot see the previous run’s temporary files. Its separate PVC is Bound and mounted, and the job metadata is present there. Which explanation best fits the observed difference in data availability?
`emptyDir` contents are tied to the Pod on its node and do not survive Pod removal or replacement on another node. The Bound PVC is a separate persistent claim and its metadata remains available. A CSI outage is less consistent with a successfully mounted claim.
:::

## Summary

- A volume source determines storage behavior; a mount path does not prove durability.
- `emptyDir` is Pod-scoped temporary storage, while PVCs can outlive Pods.
- Generic ephemeral volumes use a claim template and provisioner while following a Pod association.
- CSI capabilities vary by driver and version.
- StatefulSet claim templates provide per-replica claims, not database recovery features.
- Storage recovery requires verified backups and tested restores.
