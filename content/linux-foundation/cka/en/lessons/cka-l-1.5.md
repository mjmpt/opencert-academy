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
    checked: 2026-12-23
    expect: ["networking"]
  - url: https://kubernetes.io/docs/concepts/storage/storage-classes/
    title: "Storage Classes (Kubernetes)"
    checked: 2026-12-23
    expect: ["StorageClass provides a way for administrators to describe the classes of storage they offer"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Triage ticket: three different platform failures on a new cluster
After standing up a new lab cluster, three separate teams report trouble at the same time. One node reports `NotReady` and Pods scheduled there hang in `ContainerCreating` with sandbox network errors. A database StatefulSet cannot start because its `PersistentVolumeClaim` stays `Pending`. On a third host, containers fail immediately after scheduling and `kubectl` shows runtime socket errors. Each symptom points to a different Kubernetes extension interface: CNI, CSI, or CRI.
:::

## Why Kubernetes delegates through standard interfaces

Rather than embedding vendor-specific networking, storage, and container engine code into the Kubernetes core binaries, Kubernetes defines three stable extension contracts: the **Container Network Interface (CNI)**, the **Container Storage Interface (CSI)**, and the **Container Runtime Interface (CRI)**.

This separation lets platform operators choose implementations that match their infrastructure without modifying `kube-apiserver` or `kubelet`. A bare-metal cluster might pair `containerd` (CRI) with Calico or Cilium (CNI) and Rook-Ceph (CSI), while a managed cloud cluster pairs `containerd` with its provider's VPC CNI and block-storage CSI driver. For administrators, interface literacy turns vague outage reports into targeted component checks in under a minute.

| Interface | What it connects | Common implementations | Typical configuration / inspect path | Primary failure symptom |
|---|---|---|---|---|
| **CNI** | Container runtime / kubelet to pod network | Calico, Cilium, Flannel | `/etc/cni/net.d/`, CNI DaemonSet in `kube-system` | Node `NotReady` (`NetworkReady=false`), Pods stuck in `ContainerCreating` |
| **CSI** | Kubernetes storage controllers / kubelet to storage backends | AWS EBS CSI, Azure Disk CSI, Ceph CSI | `StorageClass.provisioner`, CSI controller & node pods | PVCs stuck in `Pending`, `FailedAttachVolume` or `FailedMount` events |
| **CRI** | `kubelet` to container runtime engine | `containerd`, `CRI-O` | `/run/containerd/containerd.sock`, `crictl` | Node `NotReady` (runtime unreachable), Pods failing with runtime errors |

## CNI: pod IP allocation and cluster networking

The **Container Network Interface (CNI)** specifies how plugins allocate an IP address to a newly created Pod network namespace, configure routing or overlay tunnels, and clean up network resources when the Pod terminates.

Kubernetes expects a flat network model: every Pod receives a unique IP address, Pods can communicate with all other Pods on any node without NAT, and agents on a node can reach all Pods on that node. Until a CNI plugin is installed and healthy, nodes remain `NotReady` because the kubelet checks for valid CNI configuration under `/etc/cni/net.d/` and binaries under `/opt/cni/bin/`.

When a CNI plugin breaks, you typically see Pods stuck in `ContainerCreating` with events referencing `FailedCreatePodSandBox` or network setup errors, and CoreDNS Pods failing to start. Restarting application Deployments will not resolve a CNI outage because the fault sits underneath the workload layer. Inspect the CNI DaemonSet Pods in `kube-system`, read their logs, and verify that the configured pod CIDR matches the cluster's `--pod-network-cidr`.

## CSI: dynamic volume provisioning and node attachment

The **Container Storage Interface (CSI)** standardizes how Kubernetes creates, deletes, snapshots, attaches, and mounts persistent storage across cloud block stores, SAN arrays, and distributed file systems.

Most modern CSI drivers deploy two components: a **controller plugin** (often a Deployment watching `PersistentVolumeClaim` objects to provision or attach volumes through storage APIs) and a **node plugin** (a DaemonSet running on each worker to format and mount volumes into Pod directories via kubelet socket registration). A `StorageClass` connects user requests to the driver through its `provisioner:` field.

When a PVC remains `Pending`, run `kubectl describe pvc <name>` first. Errors naming a missing provisioner or waiting on volume creation point to the CSI controller plugin or `StorageClass` parameters (remembering that `WaitForFirstConsumer` intentionally stays `Pending` until a Pod using the PVC is scheduled). Errors occurring after binding, such as `FailedAttachVolume` or `FailedMount`, point to the CSI node plugin, host filesystem tools, or cloud attach limits.

## CRI: the contract between kubelet and the runtime

The **Container Runtime Interface (CRI)** is the gRPC contract through which `kubelet` instructs a container runtime to pull images, create pod sandboxes, start containers, collect status, and execute probes.

Common CRI runtimes include `containerd` (socket typically `/run/containerd/containerd.sock`) and `CRI-O` (socket typically `/var/run/crio/crio.sock`). If the runtime daemon stops, runs out of disk space, or uses a mismatched cgroup driver or socket path, `kubelet` cannot create or inspect containers on that node.

When diagnosing node-local container problems, use `crictl` (the CRI-compatible CLI debugging tool) to inspect runtime truth directly:

```bash
sudo crictl info | head -25
sudo crictl pods
sudo crictl ps -a
sudo crictl images
```

`crictl` communicates directly with the CRI socket configured in `/etc/crictl.yaml` (or passed with `--runtime-endpoint`). If `kubectl` reports stale Pod states or fails to show container startup errors clearly, comparing `crictl ps -a` and `crictl logs <container-id>` against `kubelet` journal logs reveals whether the runtime itself is healthy.

:::warning Do not confuse runtime failure with workload bugs
When every Pod on one worker fails to start while identical Pods run normally on neighboring workers, check that node's CRI service status (`systemctl status containerd`), disk pressure, and CNI agent before modifying Deployment manifests.
:::

## Localize symptoms to the right interface

Use this decision tree to route the three symptoms from the brief straight to the responsible extension interface before touching any workload YAML.

```oca-lab
{
  "id": "cka-l-1-5-interface-triage",
  "type": "branch",
  "title": "Route a cluster symptom to CNI, CSI, or CRI",
  "prompt": "Select the diagnostic action that isolates the failing extension interface.",
  "trademark": "Browser simulation based on Kubernetes documentation. Kubernetes is a trademark of The Linux Foundation. OpenCert Academy is not affiliated with The Linux Foundation.",
  "start": "symptom1",
  "nodes": {
    "symptom1": {
      "prompt": "A freshly joined node stays NotReady and Pods scheduled on it stall in ContainerCreating with FailedCreatePodSandBox mentioning network plugin not ready. Which interface owns this fault?",
      "choices": [
        {
          "label": "CNI: inspect /etc/cni/net.d/ and the CNI DaemonSet in kube-system",
          "next": "symptom2",
          "verdict": "best",
          "outcome": "Correctly isolated to CNI",
          "explain": "Pod IP allocation and sandbox networking are handled by the CNI plugin, not workloads or storage."
        },
        {
          "label": "CSI: inspect StorageClass parameters and CSI node plugin logs",
          "verdict": "avoid",
          "outcome": "Wrong interface layer",
          "explain": "CSI manages PersistentVolumes and mounts, not Pod sandbox networking or node NetworkReady state."
        }
      ]
    },
    "symptom2": {
      "prompt": "A StatefulSet Pod is Pending with a PersistentVolumeClaim reporting no persistent volumes available and provisioner csi.example.org not found. Which component should you check?",
      "choices": [
        {
          "label": "CSI: verify the StorageClass provisioner name and CSI controller pods",
          "next": "symptom3",
          "verdict": "best",
          "outcome": "Correctly isolated to CSI",
          "explain": "Dynamic provisioning errors referencing a missing provisioner implicate the CSI driver or StorageClass."
        },
        {
          "label": "CRI: restart containerd and check crictl images on the worker",
          "verdict": "avoid",
          "outcome": "Wrong interface layer",
          "explain": "The Pod has not even bound storage or reached container creation on a worker yet."
        }
      ]
    },
    "symptom3": {
      "prompt": "On worker-2 alone, kubelet logs show RPC errors connecting to /run/containerd/containerd.sock. What is the fastest direct diagnostic step?",
      "choices": [
        {
          "label": "CRI: check containerd service status and test the socket with crictl",
          "verdict": "best",
          "outcome": "Correctly isolated to CRI",
          "explain": "The kubelet communicates with containerd over the CRI gRPC socket; verifying the daemon and crictl reveals runtime health immediately."
        },
        {
          "label": "CNI: delete and reapply the Calico DaemonSet manifest",
          "verdict": "avoid",
          "outcome": "Unnecessary disruption to networking",
          "explain": "A missing or unresponsive containerd socket is a CRI runtime fault on that host, not a CNI outage."
        }
      ]
    }
  }
}
```

:::predict You run `sudo crictl ps` on a worker node, and it prints an error saying it cannot connect to the runtime endpoint. Meanwhile, `kubectl get nodes` reports `Ready` because the heartbeat still worked briefly. Where should you inspect next?
Check the active runtime daemon (for example, `systemctl status containerd`), verify which socket path `kubelet` uses, and inspect `/etc/crictl.yaml` to ensure `crictl` points at the same CRI socket path.
:::

## How the three interfaces interact during Pod startup

Tracing a single stateful Pod from creation to `Running` shows exactly how CNI, CSI, and CRI hand off work to one another. First, `kube-scheduler` assigns the Pod to a worker node. Second, `kubelet` notices the assignment and coordinates any required **CSI** volume attach and mount operations so persistent directories are ready on the host filesystem. Third, `kubelet` calls the **CRI** runtime (`containerd` or `CRI-O`) to create the Pod sandbox. Fourth, the runtime invokes the **CNI** plugin configured under `/etc/cni/net.d/` to allocate a Pod IP address and attach the virtual network interface. Finally, `kubelet` asks the CRI runtime to pull the container image, start the application container with the mounted CSI volumes, and begin running probes.

Understanding that startup sequence makes event timelines effortless to read:

- A Pod stalled in `Pending` with volume events has not yet cleared the **CSI** stage.
- A Pod stalled in `ContainerCreating` with `FailedCreatePodSandBox` network messages is blocked at the **CNI** stage.
- A Pod stalled in `ContainerCreating` or `CrashLoopBackOff` with RPC, image pull, or container creation errors from the daemon is blocked at the **CRI** or image-registry stage.

Checking `kubectl describe pod` first identifies which phase stopped progressing, and then switching to the matching interface tool (`kubectl logs` on the CNI DaemonSet, `kubectl describe pvc` and CSI logs, or `crictl` and `systemctl status containerd`) reveals the root cause without restarting healthy workloads.

:::exam-lens Name the interface and the matching tool
On the CKA exam, you are not asked to write CNI, CSI, or CRI plugins from scratch. You are expected to recognize which interface owns each failure symptom, inspect CNI DaemonSets and `/etc/cni/net.d/` for networking, inspect `StorageClass` and PVC events for CSI storage, and use `crictl` plus runtime service logs for CRI issues.
:::
