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
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/storage/persistent-volumes/
    title: "Persistent Volumes (Kubernetes)"
    checked: 2026-12-23
    expect: ["PersistentVolume"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/storage/storage-classes/
    title: "Storage Classes (Kubernetes)"
    checked: 2026-12-23
    expect: ["StorageClass provides a way for administrators to describe the classes of storage they offer"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/storage/volumes/
    title: "Volumes (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["where to mount those volumes"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief A replacement report reader cannot mount its export
The data team exports an existing dataset over NFS. The platform creates a static PV for it, and the application team files a PVC in the reporting namespace. Their claim is Pending while the PV appears Available. The application manifest omitted the class and the admitted claim was assigned the cluster's default. Trace the mismatch and record how to prove the application reads the intended export after binding.
:::

## Compare the claim with a specific volume

A PersistentVolume is cluster scoped. A PersistentVolumeClaim belongs to a namespace. A Pod references a claim in its own namespace. A PV is bound to one claim at a time even when its access modes let several Pods mount it. Inspect the claim's saved storage class, requested size, access modes, and volume mode. Compare those with the corresponding fields on the PV. A PV must offer at least the requested capacity and all the requested access modes for ordinary matching. Its class and volume mode must be compatible. If the PVC supplies a selector, matching static PVs must have the requested labels. A claim with a nonempty selector cannot rely on dynamic provisioning.

In this ticket, the intended PV has no class. An omitted `storageClassName` permits assignment of a default. Explicit `storageClassName: ""` requests a PV with no class. Read the stored PVC before deciding what went wrong. A log from the original application deployment may only show the submitted manifest. The live object shows the class the binder sees.

Confirm the namespace and ownership before fixing the example. If the incorrectly admitted claim is still unbound and has no data, plan a corrected replacement with its owner. An in-use claim deserves a separate migration because replacing it can affect availability and data. A controller that owns the claim template may recreate the same mismatch until the source configuration is corrected.

| Observation | Evidence to collect | Likely layer |
|---|---|---|
| Claim is Pending and a static PV is Available | Compare class, capacity, access modes, volume mode, and labels | Binding |
| Claim has a dynamic class and is waiting for its consumer | Inspect class binding mode and consuming Pod events | Scheduling |
| Claim is Bound and Pod events report a failed mount | Confirm the bound PV and inspect Pod events and node prerequisites | Attachment or mount |
| PV is Released and still has its former claim reference | Verify policy, backend identity, and previous data ownership | Reclamation |
| PV shows Failed | Read PV events and inspect provisioner or reclamation logs | Automated reclamation |

## Reserve a static export in the practice namespace

This manifest adapts two examples in the [Kubernetes PV reference](https://v1-37.docs.kubernetes.io/docs/concepts/storage/persistent-volumes/). The [reservation example](https://v1-37.docs.kubernetes.io/docs/concepts/storage/persistent-volumes/#reserving-a-persistentvolume) pairs the claim's `volumeName` with the PV's `claimRef`. The [NFS example](https://v1-37.docs.kubernetes.io/docs/concepts/storage/persistent-volumes/#persistent-volumes) illustrates a server and exported path. Names, storage size, access mode, and reclaim policy below are chosen for the reporting ticket. The server address is a documentation placeholder. To exercise a real mount in an authorized cluster, create the `reporting` namespace, substitute an NFS server and read-only export you control, and confirm the worker nodes have the required NFS client support.

```yaml
apiVersion: v1
kind: PersistentVolume
metadata:
  name: report-export
spec:
  capacity:
    storage: 5Gi
  accessModes:
    - ReadOnlyMany
  volumeMode: Filesystem
  persistentVolumeReclaimPolicy: Retain
  storageClassName: ""
  claimRef:
    name: report-input
    namespace: reporting
  nfs:
    server: 192.0.2.10
    path: /exports/reports
    readOnly: true
---
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: report-input
  namespace: reporting
spec:
  volumeName: report-export
  storageClassName: ""
  accessModes:
    - ReadOnlyMany
  volumeMode: Filesystem
  resources:
    requests:
      storage: 2Gi
```

The claim requests a specific PV. The PV reserves itself for the namespaced claim so a compatible competing claim cannot grab it first. Kubernetes still checks the class, capacity and access modes. Pre-binding can bypass some matching criteria, including node affinity. If using a local or zonal PV, verify that a consuming Pod can schedule where the volume is accessible. The binding is exclusive between the two API objects. The access mode describes volume usage by mounts. A 2 GiB request can bind the full 5 GiB PV, and the declaration does not itself enforce an NFS export quota.

## Diagnose the remaining blocker

```oca-lab
{
  "id": "cka-l-4-3-pv-binding",
  "type": "branch",
  "title": "Trace a claim from binding to the mount",
  "prompt": "The reporting reader still cannot access its dataset. Choose a check at each layer.",
  "trademark": "Browser simulation based on Kubernetes documentation. Kubernetes is a trademark of The Linux Foundation. OpenCert Academy is not affiliated with The Linux Foundation.",
  "start": "pending",
  "nodes": {
    "pending": {
      "prompt": "The claim is Pending and the intended PV is Available. The two objects have enough capacity and the same access mode. What do you inspect before making a change?",
      "choices": [
        {"label":"Compare the saved storage classes and claim events","next":"mount","verdict":"best","outcome":"The admitted claim has a default class","explain":"The PV has no class. In this simulated case the unbound claim has no data. The owner validates a replacement with an explicit empty class, and it binds."},
        {"label":"Add storage capacity to the PV","verdict":"avoid","outcome":"The class still differs","explain":"Sufficient capacity does not override the class requirement."}
      ]
    },
    "mount": {
      "prompt":"The corrected claim is Bound. The Pod reports a failed NFS mount. What is the next check?",
      "choices": [
        {"label":"Inspect Pod events and verify NFS access from the worker","verdict":"best","outcome":"You have evidence from the mount layer","explain":"Confirm the export, network reachability, and node client requirements before changing storage objects."},
        {"label":"Clear the PV claim reference","verdict":"avoid","outcome":"The mount issue is still unresolved","explain":"The binding is established. Changing it risks the claim association and does not address the mount failure."}
      ]
    }
  }
}
```

## Verify the relationship and the application path

The first two commands below read the two sides of the binding. The third reads workload events. The last assumes a reader Pod named `report-reader` already mounts the claim at `/reports`, its container has `test`, and the export contains a read-access test file named `validation.txt`. The example reads no file contents.

```bash
kubectl get pvc report-input -n reporting -o jsonpath='{.status.phase}{" "}{.spec.volumeName}{"\n"}'
kubectl get pv report-export -o jsonpath='{.spec.claimRef.namespace}{"/"}{.spec.claimRef.name}{"\n"}'
kubectl describe pod report-reader -n reporting
kubectl exec -n reporting report-reader -- test -r /reports/validation.txt
```

Expect `Bound report-export` for the first command and `reporting/report-input` for the second once the control plane finishes binding. On the reader, reference `persistentVolumeClaim.claimName: report-input` in the Pod volumes and set the mount to read-only for the container. A Bound phase establishes that Kubernetes paired the claim and PV. The workload check verifies that the reader can reach the expected path. If the reader has more than one container, target the container that uses the export with `kubectl exec -c`. Validate that the mount source in the Pod spec matches the claim before trusting the test file result.

Use the timing of the failure to guide the next check. A Pending claim can leave the Pod unscheduled and can produce events on both objects. Check whether enough time has passed for reconciliation and whether the events still describe the current resource rather than an earlier version of the same ticket. A failed mount after binding puts the attention on accessibility, export permissions, network reachability, and the node's NFS client. Once that succeeds, a process-level permission error still merits a check of the container's user and the exported file permissions. Each observation answers a different question about how far the request progressed.

If the exercise calls for evidence after Pod replacement, use the normal workload controller in a disposable environment. Write nothing to the read-only export. Verify that a replacement Pod reads the same prearranged test file from the same claim. Record the original and replacement Pod names, the stable claim name, and the resolved PV name. This distinguishes continuity of the storage from success on a single Pod. If the workload can land on several nodes, check from the intended placements. A one-node test can miss an export permission or firewall difference elsewhere. Confirm that the test file belongs to this export and lives on the mounted path, since a file present in the container image can otherwise produce a misleading success.

For a dynamic claim, the same relationship checks apply once the discovered volume is Bound. The provisioner and StorageClass supply the new volume in place of the administrator creating the PV. A ticket that expects on-demand creation usually merits checking the StorageClass and controller events before trying a static reservation. Reserve a particular PV only when the task names an existing storage asset or when a deliberate restore plan calls for one.

With `Retain`, deleting the claim can leave a Released PV. Do not remove its former claim association until the data owner has approved the recovery or reuse procedure and verified the storage identity. Check whether a Pod still uses the claim when deletion appears stuck. Kubernetes protects in-use storage objects, so first address the consumer through a normal workload change. Avoid removing protection finalizers to make an object disappear during diagnosis.

:::exam-lens Follow the identifiers from PVC to workload
Check `spec.volumeName`, the PV's `claimRef`, and the Pod's claim reference. Distinguish binding events from mount events and identify whether a retained PV still belongs to the previous recovery process.
:::
