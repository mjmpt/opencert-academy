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
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/storage/storage-classes/
    title: "Storage Classes (Kubernetes)"
    checked: 2026-12-23
    expect: ["StorageClass provides a way for administrators to describe the classes of storage they offer"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/storage/persistent-volumes/
    title: "Persistent Volumes (Kubernetes)"
    checked: 2026-12-23
    expect: ["PersistentVolume"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/storage/dynamic-provisioning/
    title: "Dynamic Volume Provisioning (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["Dynamic volume provisioning"]
  - url: https://docs.aws.amazon.com/eks/latest/userguide/ebs-csi.html
    title: "Use Kubernetes volume storage with Amazon EBS (Amazon EKS)"
    checked: 2026-12-23
    expect: ["ebs.csi.aws.com"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief A reporting claim has no volume
The reporting team opens a ticket after creating a claim named `report-cache`. It sits Pending, and nobody has created a matching PersistentVolume by hand. The platform offers zonal storage and has agreed that this cache is disposable. The ticket asks you to verify the selected storage class, explain when a volume should appear, and distinguish normal delayed binding from a failing driver.
:::

## Read the claim the API actually accepted

A `StorageClass` describes how a cluster provides a kind of storage. Its name is what an application requests in `spec.storageClassName` on a PersistentVolumeClaim (PVC). The class selects a provisioner and passes driver-specific parameters. The PVC specifies characteristics the application needs, including size and access mode. The volume provisioner uses the resulting request to create backing storage where the driver can provide it. Kubernetes records that storage as a PersistentVolume (PV). A static PV starts with storage that already exists. The control plane can bind either kind to an eligible claim.

Check the saved claim when the application omitted the class. The control plane can assign a default class. Kubernetes uses the most recently created default if multiple classes are marked default, so treat duplicate defaults as a migration condition to investigate. When the application explicitly sets `storageClassName: ""`, it requests a volume without a class and does not receive a default. A suitable classless static volume can satisfy that request. A named class must match the class used by the volume that binds.

Names from different clusters can describe different capabilities. Read the actual class before concluding that a request called `fast-ssd` gets any particular capacity, replication, or durability. Copy the full driver name into the ticket so the platform team can look up the right controller and parameter reference. Keep the claim name, namespace, and class in the same record. Claims with the same name in two namespaces can select different classes.

| Field or state | What it tells you | What to check next |
|---|---|---|
| PVC has a class name | The request selects that class | The class's provisioner and binding mode |
| PVC has an explicit empty class | The claim seeks a classless PV | Capacity, access mode, and any selector on candidate PVs |
| Class uses `Immediate` | Binding or provisioning can start when the claim is created | Whether a provisioned volume constrains later scheduling |
| Class uses `WaitForFirstConsumer` | Scheduling a consuming Pod participates in storage selection | That the Pod references this claim and goes through the scheduler |
| Class allows expansion | A supported driver can handle a request to grow the PVC | Driver capability and resize conditions on the claim |

## Compare a driver class with the upstream local example

The first document adapts the class name and binding mode from the [upstream AWS EBS CSI driver sample](https://github.com/kubernetes-sigs/aws-ebs-csi-driver/blob/master/examples/kubernetes/dynamic-provisioning/manifests/storageclass.yaml). It uses the standard Amazon EBS CSI driver and requires that driver to be installed and authorized to create volumes. The [Amazon EKS driver guide](https://docs.aws.amazon.com/eks/latest/userguide/ebs-csi.html) distinguishes its provisioner from the one used by EKS Auto Mode. The second document is the local provisioner pattern from the [Kubernetes Storage Classes reference](https://v1-37.docs.kubernetes.io/docs/concepts/storage/storage-classes/#local), with a distinct name for this lesson. Use these examples for comparison or in a lab you administer. The exam environment may offer different classes.

```yaml
apiVersion: storage.k8s.io/v1
kind: StorageClass
metadata:
  name: report-ebs
provisioner: ebs.csi.aws.com
volumeBindingMode: WaitForFirstConsumer
reclaimPolicy: Delete
---
apiVersion: storage.k8s.io/v1
kind: StorageClass
metadata:
  name: report-local
provisioner: kubernetes.io/no-provisioner
volumeBindingMode: WaitForFirstConsumer
```

With the first class, the driver can create a volume when scheduling identifies suitable placement. With the second class, an administrator must supply a local PV, and the scheduler considers its node affinity when choosing among the static candidates. The shared binding mode does not imply the same backing storage or provisioning mechanism. Neither example sets a default annotation. The EBS example makes the disposable cache's reclaim choice explicit. Review that choice before using the same class for data that must be recovered after claim deletion.

Parameters belong to the named driver. The Kubernetes API can accept a class with parameters that the driver rejects. A provisioning event can reveal that error after a consuming Pod appears. Use the driver's documentation and inspect the controller in its deployed namespace when you have a driver error. A new class name makes it possible to test a corrected configuration separately before pointing future claims at it. A storage change on a claim that already holds data needs its own migration plan.

:::predict A new claim is Pending and its class uses WaitForFirstConsumer. No Pod references it yet. What should the event history help you confirm?
The events should confirm that the claim is waiting for its first consuming Pod. With `WaitForFirstConsumer`, binding or provisioning waits so the volume can match that Pod’s scheduling topology. Check the claim again after a Pod references it and the scheduler considers its placement.
:::

## Follow scheduling through to the mount

These read-only commands use the resource names in the ticket. They follow the [Kubernetes dynamic provisioning guide](https://v1-37.docs.kubernetes.io/docs/concepts/storage/dynamic-provisioning/) and the [binding workflow](https://v1-37.docs.kubernetes.io/docs/concepts/storage/persistent-volumes/#binding).

```bash
kubectl get pvc report-cache -n reporting -o yaml
kubectl get storageclass report-ebs -o yaml
kubectl describe pvc report-cache -n reporting
kubectl describe pod report-worker -n reporting
kubectl get pv
```

Before the Pod exists, a wait for the first consumer can be normal. Once the Pod exists, look for its claim name and the scheduling events. The scheduler evaluates requirements such as node selection, resources, and storage topology. If the Pod cannot run in an eligible zone, adding storage at random can leave a volume the Pod still cannot use. Check topology constraints in both the workload and the class. For delayed binding, use supported scheduling constraints. Setting the Pod's `nodeName` bypasses the scheduler and can leave the claim Pending.

When the scheduler finds suitable placement, a working provisioner should create a PV for the dynamic example. The claim should show Bound and identify the intended PV in `spec.volumeName`. Inspect the PV's class, claim reference, and any topology limits. Then check Pod events to confirm that the volume was attached where applicable and mounted. A Bound claim followed by a mount error moves diagnosis from the matching layer to the Pod, the node, or the storage backend. Check Pod readiness and the intended container path after the mount.

Separate the two timing cases in the ticket. An Immediate claim can bind before anyone creates a Pod, so a bound zonal volume can restrict where the future Pod runs. Under WaitForFirstConsumer, a trial Pod with the same scheduling constraints as the intended worker can establish whether the zone and class work together. Use a disposable claim in an authorized test namespace and verify the mount there. If a separate test namespace admits different policies, repeat the read-only checks on the actual reporting workload before closing the original ticket.

If the ticket requests more space, check `allowVolumeExpansion` on the class and support in the installed driver before increasing the claim's requested size. Watch the PVC's conditions and confirmed capacity, and verify filesystem capacity in the container where applicable. Editing the recorded capacity of the PV directly can interfere with the normal resize workflow.

:::exam-lens Explain a Pending claim with evidence
Start by reading the saved class and events. Distinguish a missing consumer, a scheduling constraint, and a provisioner error. Confirm both the binding and the mount once the error is resolved.
:::
