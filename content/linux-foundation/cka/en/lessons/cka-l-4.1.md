---
id: cka-l-4.1
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-4.1]
lang: en
title: "StorageClasses and dynamic provisioning"
summary: "Provision storage dynamically with StorageClasses, provisioners, parameters, and binding modes."
origin: ai-draft
sources:
  - url: https://kubernetes.io/docs/concepts/storage/storage-classes/
    title: "Storage Classes (Kubernetes)"
    checked: 2026-12-11
    expect: ["StorageClass provides a way for administrators to describe the classes of storage they offer"]
  - url: https://kubernetes.io/docs/concepts/storage/persistent-volumes/
    title: "Persistent Volumes (Kubernetes)"
    checked: 2026-12-11
    expect: ["PersistentVolume"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

Developers create PVCs that stay Pending for hours because nobody pre-creates volumes per claim. The platform introduces StorageClasses backed by CSI drivers so claims provision volumes on demand with per class performance tiers. Dynamic provisioning removes manual PV babysitting and is the default modern storage pattern CKA tests.

## What you need to know

### StorageClasses describe volume classes

A StorageClass binds a provisioner driver name, parameters passed to that driver, reclaimPolicy, volumeBindingMode, and allowed topologies. Developers reference the class name in PVC spec.storageClassName without knowing cloud disk types. Parameters such as disk type, IOPS tier, or filesystem type encode platform offerings as named classes like fast-ssd and bulk-hdd. The default StorageClass annotation marks the class used when PVCs omit the field. The scenario labels gold class default for production, silver for staging cost control.

Classes are product offerings. PVCs consume classes, not disks.

### CSI provisioners create volumes on demand

Dynamic provisioning calls the CSI controller provisioner to create a volume sized from the PVC request, then binds claim to volume. Provisioner pods run in kube-system or driver namespaces. Pending PVCs with provisioner events reveal driver or parameter failures. Static provisioning with manually created PVs remains supported for specialised cases. The administrator diagnoses a Pending claim from events naming an invalid parameter against the gold class, fixes parameters, and watches binding complete. Provisioner literacy turns storage tickets into driver parameter checks.

Pending claims name provisioner faults in events. Read them first.

### Binding modes decide when volumes appear

volumeBindingMode Immediate provisions volumes as soon as PVCs appear. WaitForFirstConsumer delays provisioning until a pod consuming the claim is scheduled, enabling topology aware provisioning near the workload. Delayed binding prevents volumes created in wrong zones for zone pinned drivers. The scenario adopts WaitForFirstConsumer after cross zone attach failures stranded volumes. Exam tasks distinguish binding modes through PVC timing behaviour. Default Immediate is correct for topology agnostic drivers.

WaitForFirstConsumer trades immediacy for correct placement.

### Expansion depends on driver capability

StorageClasses with allowVolumeExpansion true permit PVC expansion requests where CSI drivers support resizing, typically online for many cloud disks with node expansion steps. Non-expandable classes reject growth requiring workload migration instead. The scenario checks expansion capability before promising growth to developers. Parameter and policy fields together describe class capabilities applications depend on. Understanding class attributes prevents designing claims against capabilities drivers do not offer.

Expansion is a class capability, not a universal right. Check allowVolumeExpansion.

Verification means reading cluster state back through a second command rather than remembering the apply you issued. For the endless Pending claims, describe the object with kubectl get and kubectl describe, then check the fields that grade the task: image, replicas, ready count, endpoints, bindings, or conditions. Watch rollout and readiness settle instead of assuming the API accepted equals the cluster converged, because controllers reconcile asynchronously and exam snapshots wait for ready state. Check neighbours too: a Service with the wrong selector, a PVC bound to the wrong PV, or a NetworkPolicy selecting the wrong pods all pass apply while failing behaviour. Record the exact kubectl output with timestamps in the ticket, since on a performance exam the controller-visible state is the only evidence that counts, and behaviour after your fix is what the grader simulates. Treat the endless Pending claims as a convergence problem rather than a single command: the API server accepting your manifest is the starting pistol, not the finish line, because controllers, kubelets, and cloud integrations each need their own reconciliation passes before the desired state becomes observable behaviour. Build second-source checks matched to the object type. Deployments converge through ReplicaSet counts and rollout status. Services prove themselves through DNS answers and endpoint slices, never through Service YAML alone. Storage claims prove themselves through Bound status and successful pod mounts in sequence. Nodes prove themselves through conditions returning to Ready with kubelet logs free of the original fault. When two sources disagree, the controller-visible runtime state wins over configuration intentions, and the fix belongs at the source layer feeding the mistaken view. Record command output with timestamps in the ticket, enrol a peer to reproduce your checks without your narration, and only then declare completion. That discipline converts lucky applies into defensible operations, and on a timed performance exam it also stops the most expensive failure mode of all: moving to the next task while the previous one quietly never converged. Under time pressure, run the fastest read-only proof first and the slowest convergence watch second, so partial progress is banked in evidence before the clock forces a decision about where attention earns the most marks.

## How it works in practice

Offer gold and silver storage classes and prove dynamic provisioning.

1. Create StorageClasses for fast and bulk tiers with CSI provisioner names.
2. Mark the production class as default with annotation.
3. Set WaitForFirstConsumer on the topology aware class.
4. Create PVCs in each class and verify dynamic binding.
5. Inspect provisioner events for a deliberately invalid parameter then fix it.

```yaml
apiVersion: storage.k8s.io/v1
kind: StorageClass
metadata:
  name: fast-ssd
  annotations: {storageclass.kubernetes.io/is-default-class: "true"}
provisioner: ebs.csi.aws.com
parameters: {type: gp3, encrypted: "true"}
reclaimPolicy: Delete
volumeBindingMode: WaitForFirstConsumer
allowVolumeExpansion: true
```

The StorageClass names the CSI provisioner, passes type and encryption parameters, deletes volumes with claims by reclaim policy, waits for first consumer placement, and permits expansion. Default annotation makes omitting storageClassName land here. Each field maps to observable PVC behaviour exam tasks verify through binding timing and events.

| Field | Controls | Symptom when wrong |
|---|---|---|
| provisioner | Driver creating volumes | Pending PVC, provisioner events |
| parameters | Driver specific options | Provision errors naming parameters |
| volumeBindingMode | When provisioning occurs | Wrong zone volumes stranded |
| reclaimPolicy | Volume fate at claim deletion | Data loss or orphaned disks |

## Common pitfalls

- **Every PVC needs manual PVs mindset.** Dynamic provisioning exists. Prefer classes.
- **Wrong provisioner name typos.** Claims pend forever. Events name failures.
- **Immediate binding for zonal drivers.** Volumes strand cross zone. WaitForFirstConsumer.
- **Default class accidents.** Omitted fields land somewhere. Annotate defaults deliberately.
- **Expansion promises without capability.** Claims reject growth. Check allowVolumeExpansion.

## Exam focus

- Define StorageClasses with provisioners and parameters.
- Provision volumes dynamically from PVC requests.
- Choose volumeBindingMode by topology needs.
- Verify provisioner events and binding outcomes.

## Summary

- The endless pending claims comes first: read current cluster state before changing anything.
- **StorageClasses describe volume classes**: A StorageClass binds a provisioner driver name, parameters passed to that driver, reclaimPolicy, volumeBindingMode, and allowed topologies.
- **CSI provisioners create volumes on demand**: Dynamic provisioning calls the CSI controller provisioner to create a volume sized from the PVC request, then binds claim to volume.
- **Binding modes decide when volumes appear**: volumeBindingMode Immediate provisions volumes as soon as PVCs appear.
- **Expansion depends on driver capability**: StorageClasses with allowVolumeExpansion true permit PVC expansion requests where CSI drivers support resizing, typically online for many cloud disks with node expansion steps.
- Prove controller-visible state with describe output and ready counts, not apply success alone.
