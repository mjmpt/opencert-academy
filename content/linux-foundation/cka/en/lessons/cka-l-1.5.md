---
id: cka-l-1.5
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-1.5]
lang: en
title: "Extension interfaces: CNI, CSI, and CRI"
summary: "Understand the roles of CNI networking, CSI storage, and CRI container runtimes in cluster architecture."
origin: ai-draft
sources:
  - url: https://kubernetes.io/docs/concepts/cluster-administration/networking/
    title: "Cluster Networking (Kubernetes)"
    checked: 2026-12-11
    expect: ["networking"]
  - url: https://kubernetes.io/docs/concepts/storage/storage-classes/
    title: "Storage Classes (Kubernetes)"
    checked: 2026-12-11
    expect: ["StorageClass provides a way for administrators to describe the classes of storage they offer"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A new cluster installs cleanly but pods cannot reach each other, volumes fail to attach, and nodes report no container runtime. Three different extension interfaces are involved, and the administrator diagnoses by interface: networking first, then storage, then runtime. The CKA curriculum tests architecture understanding here, not plugin development, so knowing responsibilities and failure symptoms is the point.

## What you need to know

### CNI gives pods their network

The Container Network Interface defines how pods get IP addresses and connectivity when kubelet creates them. A CNI plugin such as Calico, Cilium, Flannel, or a cloud provider plugin programmes node networking so pod-to-pod traffic works cluster wide. Until a CNI is installed, nodes stay NotReady and pod networking fails. CNI configuration lives on each node under /etc/cni/net.d and is managed by the plugin installation. Symptoms of CNI failure include pods stuck in ContainerCreating with network setup errors in events. The fix is installing or repairing the plugin, not editing workloads.

NotReady plus ContainerCreating network errors points at CNI before workloads.

### CSI attaches storage through drivers

The Container Storage Interface standardises storage drivers so Kubernetes can talk to cloud block stores, SANs, and NAS systems uniformly. A CSI driver provides node plugin pods on each node and a controller plugin managing volumes. StorageClass parameters reference the driver provisioner, and dynamic provisioning calls the driver to create volumes. When CSI is absent, PVCs stay Pending with events naming the missing provisioner. CSI health shows as driver pods Ready in kube-system. The curriculum expects recognising CSI roles and symptoms, not writing drivers.

Pending PVCs with provisioner errors implicate CSI or StorageClass parameters.

### CRI is the kubelet to runtime contract

The Container Runtime Interface lets kubelet talk to containerd, CRI-O, or another runtime uniformly. kubelet configuration names the CRI socket, commonly /run/containerd/containerd.sock. Runtime failure symptoms include pods failing to start with runtime errors, image pull failures localised per node, and kubelet logs naming socket problems. crictl is the debugging tool for runtime state: images, containers, and pods visible to the runtime itself. Architecture questions test which component owns which failure: CRI runtime, CNI network, CSI storage, kubelet orchestration.

Use crictl to see runtime truth when kubelet and pods disagree.

### Interfaces decouple Kubernetes from vendors

Standard interfaces let clusters swap CNI, CSI, and CRI implementations without changing Kubernetes core. Cloud managed clusters integrate provider plugins by default. Exam scenarios describe symptoms and ask which interface or component is responsible, or which tool inspects it. The administrator in the scenario checks node readiness for CNI, PVC events for CSI, and crictl for CRI in that diagnostic order. Interface literacy turns vague cluster failures into localised component checks within minutes.

Localise by interface first: network, storage, runtime, then workload design.

Verification means reading cluster state back through a second command rather than remembering the apply you issued. For the three interface failures, describe the object with kubectl get and kubectl describe, then check the fields that grade the task: image, replicas, ready count, endpoints, bindings, or conditions. Watch rollout and readiness settle instead of assuming the API accepted equals the cluster converged, because controllers reconcile asynchronously and exam snapshots wait for ready state. Check neighbours too: a Service with the wrong selector, a PVC bound to the wrong PV, or a NetworkPolicy selecting the wrong pods all pass apply while failing behaviour. Record the exact kubectl output with timestamps in the ticket, since on a performance exam the controller-visible state is the only evidence that counts, and behaviour after your fix is what the grader simulates. Treat the three interface failures as a convergence problem rather than a single command: the API server accepting your manifest is the starting pistol, not the finish line, because controllers, kubelets, and cloud integrations each need their own reconciliation passes before the desired state becomes observable behaviour. Build second-source checks matched to the object type. Deployments converge through ReplicaSet counts and rollout status. Services prove themselves through DNS answers and endpoint slices, never through Service YAML alone. Storage claims prove themselves through Bound status and successful pod mounts in sequence. Nodes prove themselves through conditions returning to Ready with kubelet logs free of the original fault. When two sources disagree, the controller-visible runtime state wins over configuration intentions, and the fix belongs at the source layer feeding the mistaken view. Record command output with timestamps in the ticket, enrol a peer to reproduce your checks without your narration, and only then declare completion. That discipline converts lucky applies into defensible operations, and on a timed performance exam it also stops the most expensive failure mode of all: moving to the next task while the previous one quietly never converged. Under time pressure, run the fastest read-only proof first and the slowest convergence watch second, so partial progress is banked in evidence before the clock forces a decision about where attention earns the most marks.

## How it works in practice

Diagnose three simulated extension failures by interface.

1. Check node conditions and pod events for CNI symptoms on a NotReady node.
2. Inspect Pending PVC events for CSI provisioner errors.
3. Use crictl images and crictl pods on a node where containers will not start.
4. Map each symptom to CNI, CSI, or CRI responsibility.
5. Verify kubelet CRI socket configuration matches the installed runtime.

```bash
kubectl get nodes
kubectl describe node node2 | grep -i -A3 Conditions
kubectl get pods -A | grep -i containercreating
kubectl describe pvc data-release | grep -i -A5 Events
sudo crictl images | head
sudo crictl pods
```

Node conditions separate network readiness from runtime readiness. PVC events name the provisioner path for storage failures. crictl reads runtime state directly, bypassing kubelet reporting layers. Together the three checks assign each failure to its interface instead of shotgun restarting workloads.

| Interface | Responsibility | Failure symptom |
|---|---|---|
| CNI | Pod networking and IPs | NotReady nodes, network setup events |
| CSI | Volume provisioning and attach | Pending PVCs, provisioner errors |
| CRI | Container lifecycle via kubelet | Start failures, crictl discrepancies |

## Common pitfalls

- **Restarting workloads for platform faults.** CNI and CSI failures ignore pod restarts. Fix the interface.
- **Editing workloads for pending PVCs.** Provisioner errors live in StorageClass and driver pods. Inspect events.
- **Trusting kubectl alone for runtime state.** crictl shows runtime truth. Compare both views.
- **Blaming kubelet for CNI outages.** Kubelet reports conditions correctly. Read the condition reasons.
- **Ignoring interface ownership in answers.** Exam tasks localise by component. Name the interface.

## Exam focus

- Explain CNI, CSI, and CRI responsibilities.
- Recognise interface failure symptoms in events and conditions.
- Inspect runtime state with crictl.
- Localise faults by interface before touching workloads.

## Summary

- The three interface failures comes first: read current cluster state before changing anything.
- **CNI gives pods their network**: The Container Network Interface defines how pods get IP addresses and connectivity when kubelet creates them.
- **CSI attaches storage through drivers**: The Container Storage Interface standardises storage drivers so Kubernetes can talk to cloud block stores, SANs, and NAS systems uniformly.
- **CRI is the kubelet to runtime contract**: The Container Runtime Interface lets kubelet talk to containerd, CRI-O, or another runtime uniformly.
- **Interfaces decouple Kubernetes from vendors**: Standard interfaces let clusters swap CNI, CSI, and CRI implementations without changing Kubernetes core.
- Prove controller-visible state with describe output and ready counts, not apply success alone.
